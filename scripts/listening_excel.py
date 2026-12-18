"""读取旧版 Sakura 听力教材，保留题号、原文、校验状态和音频切片。"""
import re
import sys
import subprocess
from pathlib import Path
from typing import Any

from openpyxl import load_workbook

def parse_time_ms(value: Any) -> int:
    if value is None or value == "":
        raise ValueError("音频起止时间不能为空")
    if hasattr(value, "hour") and hasattr(value, "minute") and hasattr(value, "second"):
        return ((value.hour * 60 + value.minute) * 60 + value.second) * 1000 + round(value.microsecond / 1000)
    if isinstance(value, (int, float)):
        return round(float(value) * 86_400_000)
    text = str(value).strip()
    m = re.fullmatch(r"(?:(\d+):)?(\d{1,2}):(\d{2})(?:\.(\d{1,3}))?", text)
    if not m:
        raise ValueError(f"时间格式错误：{text!r}，应为 HH:MM:SS.mmm")
    hours = int(m.group(1) or 0)
    minutes = int(m.group(2))
    seconds = int(m.group(3))
    millis = int((m.group(4) or "0").ljust(3, "0"))
    if minutes >= 60 or seconds >= 60:
        raise ValueError(f"时间值无效：{text!r}")
    return ((hours * 60 + minutes) * 60 + seconds) * 1000 + millis


def read_metadata(ws) -> dict[str, str]:
    result = {}
    for key, value in ws.iter_rows(min_row=3, min_col=1, max_col=2, values_only=True):
        if key:
            result[str(key).strip()] = "" if value is None else str(value).strip()
    return result


def ffprobe_duration_ms(path: Path) -> int:
    try:
        output = subprocess.check_output(
            ["ffprobe", "-protocol_whitelist", "file", "-v", "error", "-show_entries", "format=duration",
             "-of", "default=noprint_wrappers=1:nokey=1", str(path)],
            stderr=subprocess.STDOUT, text=True, timeout=30,
        ).strip()
    except subprocess.TimeoutExpired as exc:
        raise RuntimeError("ffprobe 读取音频超时") from exc
    except FileNotFoundError as exc:
        raise RuntimeError("找不到 ffprobe，请先安装 FFmpeg 并确保 ffprobe 在 PATH 中") from exc
    except subprocess.CalledProcessError as exc:
        raise RuntimeError(f"ffprobe 无法读取音频：{path}\n{exc.output}") from exc
    if not output:
        raise RuntimeError(f"无法获取音频时长：{path}")
    return round(float(output) * 1000)


def requires_image(meta: dict[str, str], qno: int, review: str) -> bool:
    return (
        "图片待补充" in review
        or (meta.get("导入批次键") == "N3_UNIT1_KADAI_RIKAI" and qno in (3, 23))
    )


def load_questions(workbook_path: Path, *, publish_all=False) -> tuple[dict[str, str], list[dict[str, Any]]]:
    wb = load_workbook(workbook_path, data_only=True)
    if "基本信息" not in wb.sheetnames or "题目录入" not in wb.sheetnames:
        raise ValueError("Excel 必须包含「基本信息」和「题目录入」两个工作表")
    meta = read_metadata(wb["基本信息"])
    ws = wb["题目录入"]
    headers = [str(c.value).strip() if c.value is not None else "" for c in ws[4]]
    col = {name: index for index, name in enumerate(headers)}
    required = [
        "题号", "选项1", "选项2", "选项3", "选项4",
        "参考答案（1-4）", "参考答案内容", "音频开始时间", "音频结束时间", "听力原文（日文）",
        "题目配图路径（非选项）", "人工校验状态", "题目状态", "解析（日文）", "解析（中文）",
    ]
    if publish_all:
        required.remove("题目状态")
        required.remove("人工校验状态")
    for name in required:
        if name not in col:
            raise ValueError(f"Excel 缺少列：{name}")

    questions: list[dict[str, Any]] = []
    seen: set[int] = set()
    for row_no in range(5, ws.max_row + 1):
        raw_qno = ws.cell(row_no, col["题号"] + 1).value
        if raw_qno is None or str(raw_qno).strip() == "":
            continue
        if str(raw_qno).strip() == "例题":
            continue

        qno = int(raw_qno)
        if qno in seen:
            raise ValueError(f"题号重复：{qno}")
        seen.add(qno)

        def get(name: str) -> str:
            value = ws.cell(row_no, col[name] + 1).value
            return "" if value is None else str(value).strip()

        options = [get(f"选项{i}") for i in range(1, 5)]
        if "选项数" in col and get("选项数"):
            count = int(get("选项数"))
            if count not in (2,3,4) or any(options[count:]):
                raise ValueError(f"第 {qno} 题选项数错误")
            options = options[:count]
        if any(options) and not all(options):
            raise ValueError(f"第 {qno} 题缺少文字选项；文字选项需完整填写，纯音频题可全部留空")
        answer_raw = get("参考答案（1-4）")
        answer = int(answer_raw) if answer_raw else None
        if answer is None or not 1 <= answer <= len(options):
            raise ValueError(f"第 {qno} 题答案超出选项范围")

        start_ms = parse_time_ms(ws.cell(row_no, col["音频开始时间"] + 1).value)
        end_ms = parse_time_ms(ws.cell(row_no, col["音频结束时间"] + 1).value)
        if start_ms < 0 or end_ms <= start_ms:
            raise ValueError(f"第 {qno} 题音频结束时间必须晚于开始时间")

        # 課題理解の質問は音声で提示するため、紙面上の独立した question prompt は空欄。
        prompt = get("题干") if "题干" in col else ""
        status = "published" if publish_all else (get("题目状态") or "draft")
        review = (get("人工校验状态") if "人工校验状态" in col else "") or "待核对"
        if status not in ("draft", "published"):
            raise ValueError(f"第 {qno} 题状态必须为 draft 或 published")
        image_path = get("题目配图路径（非选项）")

        if publish_all:
            if requires_image(meta, qno, review) and not image_path:
                print(f"警告：第 {qno} 题缺少配图，仍按 --publish-all 处理。", file=sys.stderr)
            if not get("解析（日文）") or not get("解析（中文）"):
                print(f"警告：第 {qno} 题解析不完整。", file=sys.stderr)
        elif status == "published":
            if answer is None:
                raise ValueError(f"第 {qno} 题设为 published，但没有正确答案")
            if review != "已核对":
                raise ValueError(f"第 {qno} 题设为 published，人工校验状态必须为「已核对」")
            if not get("解析（日文）") or not get("解析（中文）"):
                raise ValueError(f"第 {qno} 题设为 published，但日文或中文解析为空")
            if requires_image(meta, qno, review) and not image_path:
                raise ValueError(f"第 {qno} 题是图片题干，发布前必须填写题目配图路径（非选项）")

        questions.append({
            "qno": qno,
            "prompt": prompt,
            "options": options,
            "answer": answer,
            "start_ms": start_ms,
            "end_ms": end_ms,
            "transcript": get("听力原文（日文）"),
            "prompt_image_path": image_path,
            "status": status,
            "review": review,
            "explanation": "【日本語の解説】" + get("解析（日文）") + "\n【中文解析】" + get("解析（中文）"),
            "subtitle": get("字幕路径") if "字幕路径" in col else "",
            "note": get("录入备注") if "录入备注" in col else "",
        })

    questions.sort(key=lambda q: q["qno"])
    if not questions or [q["qno"] for q in questions] != list(range(1, len(questions) + 1)):
        raise ValueError("正式题号必须从 1 开始连续编号；例题自动跳过")
    wb.close()
    return meta, questions


def image_file(folder: Path, configured: str, filename: str, number: int) -> str:
    """优先按图片根目录解析，同时兼容原先已填写 image/ 前缀的表格。"""
    base = folder.resolve()
    prefix = Path((configured.strip() or ".").replace("\\", "/"))
    name = Path(filename.strip().replace("\\", "/"))
    root = (base / prefix).resolve()
    if not root.is_relative_to(base):
        raise ValueError(f"图片根目录超出 Excel 所在目录：{root}")
    direct = (base / name).resolve()
    # 已包含目录前缀时避免重复拼接，例如 image/image/01.png。
    if name.is_absolute() or name.is_relative_to(prefix):
        candidates = [direct]
    else:
        candidates = list(dict.fromkeys([(root / name).resolve(), direct]))
    for candidate in candidates:
        if not candidate.is_relative_to(base):
            raise ValueError(f"第 {number} 题配图超出 Excel 所在目录：{candidate}")
        if candidate.is_file():
            return candidate.relative_to(base).as_posix()
    tried = "、".join(str(x) for x in candidates)
    raise FileNotFoundError(f"第 {number} 题未找到配图，已检查：{tried}")


def listening_workbook(path: Path, *, publish_all=False) -> dict:
    meta, rows = load_questions(path, publish_all=publish_all)
    level = meta.get("等级", "")
    typ = meta.get("题型代码", "")
    batch = meta.get("导入批次键", "")
    if not re.fullmatch(r"N[1-5]", level) or not re.fullmatch(r"listening_[a-z_]+", typ):
        raise ValueError("请检查基本信息中的等级和听力题型代码")
    if not re.fullmatch(r"[A-Za-z0-9_-]{1,140}", batch):
        raise ValueError("请检查导入批次键")
    title = meta.get("材料标题") or path.stem
    audio = (meta.get("音频文件") or "audio.m4a").replace("\\", "/")
    source = (path.parent / audio).resolve()
    if not source.is_relative_to(path.parent) or not source.is_file():
        raise ValueError(f"找不到 Excel 所在目录内的音频 {audio}")
    duration = ffprobe_duration_ms(source)
    materials, questions = [], []
    for row in rows:
        n = row["qno"]
        code = f"{batch}_Q{n:02d}"
        if row["end_ms"] > duration:
            raise ValueError(f"第 {n} 题音频结束时间超过总时长 {duration} ms")
        media = [dict(role="audio", file=audio, duration_ms=duration,
                      start_ms=row["start_ms"], end_ms=row["end_ms"])]
        if row["prompt_image_path"]:
            image = image_file(path.parent, meta.get("图片根目录", ""), row["prompt_image_path"], n)
            media.append(dict(role="image", file=image))
        if row["subtitle"]:
            media.append(dict(role="subtitle", file=row["subtitle"].replace("\\", "/")))
        materials.append(dict(code=code,title=f"{title} 問題{n:02d}",
                              transcript=row["transcript"],media=media))
        presentation = dict(question_no=n,review_status=row["review"],
                            source_note=row["note"],prompt_image=bool(row["prompt_image_path"]),
                            option_mode="text" if any(row["options"]) else "audio",
                            audio_start_ms=row["start_ms"],audio_end_ms=row["end_ms"])
        questions.append(dict(code=code,type_code=typ,material_code=code,
                              stem=row["prompt"],choices=row["options"],answer=row["answer"],
                              status=row["status"],explanation=row["explanation"],
                              presentation=presentation))
    return dict(level=level,materials=materials,questions=questions)
