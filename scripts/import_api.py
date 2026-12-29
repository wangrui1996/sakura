"""Sakura Excel 导入客户端，仅接受 .xlsx 工作簿。"""
import argparse
import json
import os
import re
from datetime import time, timedelta
import subprocess
import sys
import uuid
from zipfile import BadZipFile
from pathlib import Path
from urllib.request import Request, HTTPRedirectHandler, build_opener
from urllib.error import HTTPError, URLError

ROUTES = {"reading-analysis": "reading-analysis", "reading": "questions", "listening": "questions", "questions": "questions", "vocabulary": "learning/vocabulary",
          "grammar": "learning/grammar", "papers": "papers"}


class NoRedirect(HTTPRedirectHandler):
    def redirect_request(self, *args, **kwargs):
        return None


def post(url, path, data, content_type):
    token = os.environ.get("ADMIN_IMPORT_TOKEN", "")
    if not token:
        raise ValueError("请设置 ADMIN_IMPORT_TOKEN")
    headers = {"Authorization": "Bearer " + token, "Content-Type": content_type}
    req = Request(url.rstrip("/") + "/api/v1/admin/" + path, data=data, headers=headers)
    try:
        with build_opener(NoRedirect()).open(req, timeout=120) as res:
            return json.load(res)
    except HTTPError as exc:
        raise ValueError(f"{path} HTTP {exc.code} {exc.read(1024).decode(errors='replace')}") from exc


def upload(url, file, duration=None):
    if file.stat().st_size > 64 << 20:
        raise ValueError(f"{file.name} 超过 64 MiB")
    boundary = uuid.uuid4().hex
    suffix = file.suffix.lower()
    if not suffix.isascii() or not suffix[1:].isalnum():
        raise ValueError(f"无法识别文件扩展名 {file.name}")
    prefix = ""
    if duration is not None:
        prefix += f'--{boundary}\r\nContent-Disposition: form-data; name="duration_ms"\r\n\r\n{int(duration)}\r\n'
    prefix += f'--{boundary}\r\nContent-Disposition: form-data; name="file"; filename="asset{suffix}"\r\nContent-Type: application/octet-stream\r\n\r\n'
    data = prefix.encode() + file.read_bytes() + f"\r\n--{boundary}--\r\n".encode()
    return post(url, "media", data, "multipart/form-data; boundary=" + boundary)


def clip_time_ms(value, code):
    """支持文本时间、Excel 时间和累计时长。"""
    if isinstance(value, time):
        return ((value.hour * 60 + value.minute) * 60 + value.second) * 1000 + round(value.microsecond / 1000)
    if isinstance(value, timedelta):
        return round(value.total_seconds() * 1000)
    match = re.fullmatch(r"(?:(\d+):)?(\d{1,2}):([0-5]\d)(?:\.(\d{1,3}))?", str(value).strip())
    if not match or (match[1] and int(match[2]) >= 60):
        raise ValueError(f"材料 {code} 时间 {value!r} 无效，请使用 HH:MM:SS.mmm")
    hours, minutes, seconds, fraction = match.groups()
    return ((int(hours or 0) * 60 + int(minutes)) * 60 + int(seconds)) * 1000 + int((fraction or '').ljust(3, '0'))


def expand_audio(data):
    """将工作簿级文件名和各材料时间段转换为后端已有的 media 结构。"""
    source = data.pop("audio_file", None)
    for material in data.get("materials", []):
        start = material.pop("start_time", None)
        end = material.pop("end_time", None)
        if start is None and end is None:
            continue
        code = material.get("code", "")
        if not isinstance(source, str) or not source.strip():
            raise ValueError(f"材料 {code} 使用了时间段，请先在基础表填写 audio_file")
        if start is None or end is None:
            raise ValueError(f"材料 {code} 请同时填写 start_time 和 end_time")
        start_ms, end_ms = clip_time_ms(start, code), clip_time_ms(end, code)
        if not 0 <= start_ms < end_ms:
            raise ValueError(f"材料 {code} 需要 0 ≤ 开始时间 < 结束时间")
        media = material.setdefault("media", [])
        if any(entry.get("role") == "audio" for entry in media):
            raise ValueError(f"材料 {code} 已有音频，请勿同时设置共享录音时间段")
        media.insert(0, dict(role="audio", file=source.strip().replace(chr(92), "/"),
                             start_ms=start_ms, end_ms=end_ms))


def workbook(path, kind=None):
    from openpyxl import load_workbook
    book = load_workbook(path, read_only=True, data_only=False)
    data = {}
    sheets = {"基础": "base", "材料": "materials", "题目": "questions",
              "知识点": "items", "单元大题": "unit_groups", "试卷": "papers"}
    try:
        if kind in ('reading-analysis','questions','reading','vocabulary','grammar'):
            if __package__:
                from .study_excel import convert
            else:
                from study_excel import convert
            converted = convert(book, kind)
            if converted is not None:
                return converted
        if "试卷信息" in book.sheetnames:
            if __package__:
                from .paper_excel import paper_workbook
            else:
                from paper_excel import paper_workbook
            return paper_workbook(book, path, clip_time_ms)
        for sheet in book:
            if sheet.title not in sheets:
                raise ValueError("无法识别工作表 " + sheet.title)
            key = sheets[sheet.title]
            rows = iter(sheet.values)
            headers = next(rows, ())
            if not headers or not all(isinstance(h,str) and h for h in headers) or len(set(headers)) != len(headers):
                raise ValueError(sheet.title + " 表头为空或重复")
            opts = [k for k in headers if k.startswith("choice_")]
            if opts != [f"choice_{n+1}" for n in range(len(opts))]:
                raise ValueError("请按 choice_1、choice_2 等连续顺序填写选项列")
            records = []
            for i, row in enumerate(rows, 2):
                if all(v is None for v in row):
                    continue
                record = {}
                choices = []
                for name, value in zip(headers, tuple(row)+(None,)*len(headers)):
                    if isinstance(value, str) and value.startswith('='):
                        raise ValueError(f"{sheet.title} 第{i}行请用文本替代公式")
                    if name.startswith("choice_"):
                        choices.append('' if value is None else str(value))
                    elif value is not None:
                        if name in ('code','material_code','reading','accent'):
                            value = str(value)
                        if name in ('questions','item_nos','unit_questions'):
                            value = [s.strip() for s in str(value).split(',')]
                        if name in ('media','sections','presentation','unit') or (name=='content' and (key=='items' or str(value).lstrip().startswith(('[','{')))):
                            try:
                                value = json.loads(value)
                            except ValueError as exc:
                                raise ValueError(f"{sheet.title} 第{i}行 {name} JSON 无效") from exc
                        record[name] = value
                # option_count 仅供 Excel 转换使用。旧表未指定时保留全部选项，
                # 因为听力题的有效选项可能全部没有文字。
                if key == "questions" and "option_count" in record:
                    count = record.pop("option_count")
                    if isinstance(count, str) and count.strip().isdecimal():
                        count = int(count.strip())
                    if type(count) is not int or not 2 <= count <= min(10, len(choices)):
                        raise ValueError(f"题目 第{i}行 option_count 应为 2 至 10 的整数，且不能超过选项列数")
                    if any(text.strip() for text in choices[count:]):
                        raise ValueError(f"题目 第{i}行 option_count 以外的选项仍有内容，请检查")
                    answer = record.get("answer")
                    if type(answer) is not int or not 1 <= answer <= count:
                        raise ValueError(f"题目 第{i}行 answer 应为 1 至 {count} 的整数")
                    choices = choices[:count]
                if choices:
                    record["choices"] = choices
                records.append(record)
            if key == "base":
                if len(records)!=1:
                    raise ValueError("基础表应有一行数据")
                data.update(records[0])
            elif records:
                data[key] = records
    finally:
        book.close()
    if "level" not in data:
        raise ValueError("缺少基础表 level")
    expand_audio(data)
    return data


def audio_duration_ms(file):
    """读取带切片的本地音频时长，同一文件只探测一次。"""
    try:
        result = subprocess.run(
            ["ffprobe", "-v", "error", "-protocol_whitelist", "file",
             "-select_streams", "a:0", "-show_entries", "stream=index:format=duration",
             "-of", "json", str(file)], capture_output=True, text=True,
            check=True, timeout=30,
        )
        info = json.loads(result.stdout)
        if not info.get("streams"):
            raise ValueError("未找到音轨")
        duration = round(float(info["format"]["duration"]) * 1000)
        if duration <= 0:
            raise ValueError("时长必须为正数")
        return duration
    except FileNotFoundError as exc:
        raise RuntimeError("请安装 FFmpeg 并将 ffprobe 加入 PATH") from exc
    except (subprocess.SubprocessError, ValueError, TypeError, KeyError, OverflowError) as exc:
        raise ValueError(f"无法读取音频时长 {file.name}，请检查录音文件：{exc}") from exc


def send(url, kind, path, check=False, *, publish_all=False):
    path = Path(path).expanduser().resolve()
    if path.suffix.lower() != ".xlsx":
        raise ValueError("仅支持 .xlsx 文件")
    if kind == "listening":
        if __package__:
            from .listening_excel import listening_workbook
        else:
            from listening_excel import listening_workbook
        data = listening_workbook(path, publish_all=publish_all)
        published = sum(q["status"] == "published" for q in data["questions"])
        print(f"本次计划发布 {published} 题，草稿 {len(data['questions']) - published} 题。")
    else:
        data = workbook(path, kind)
        if data.get("papers") and kind != "papers":
            raise ValueError("整卷请使用 papers 导入")
    root = path.parent.resolve()
    pending = []
    cache = {}
    durations = {}
    for material in data.get("materials", []):
        for entry in material.get("media", []):
            if "file" not in entry:
                continue
            file = (root / entry["file"]).resolve()
            if "asset_id" in entry:
                raise ValueError(f"材料 {material.get('code')} 不能同时填写 asset_id 和 file")
            if not file.is_relative_to(root):
                raise ValueError(f"媒体文件超出 Excel 所在目录：{file}")
            if not file.is_file():
                raise FileNotFoundError(f"找不到媒体文件：{file}")
            if entry.get("role") == "audio" and ("start_ms" in entry or "end_ms" in entry):
                start, end = entry.get("start_ms"), entry.get("end_ms")
                if entry.get("duration_ms") is None:
                    if file not in durations:
                        durations[file] = audio_duration_ms(file)
                    entry["duration_ms"] = durations[file]
                total = entry["duration_ms"]
                if not all(type(v) is int for v in (start, end, total)) or not 0 <= start < end <= total:
                    raise ValueError(f"材料 {material.get('code')} 切片 {start}–{end} ms 无效，音频总长 {total} ms")
            pending.append((entry, file))
    if check:
        return data
    for entry, file in pending:
        key = (file,entry.pop("duration_ms", None))
        if key not in cache:
            cache[key] = upload(url,*key)["asset_id"]
        entry.pop("file")
        entry["asset_id"] = cache[key]
    return post(url,"import/"+ROUTES[kind],json.dumps(data,ensure_ascii=False).encode(),"application/json")


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("kind", choices=ROUTES)
    parser.add_argument("files", type=Path, nargs="+",help="Excel 工作簿，扩展名为 .xlsx")
    parser.add_argument("--url",default=os.getenv("SAKURA_URL","http://127.0.0.1:18084"))
    parser.add_argument("--preview", action="store_true",help="只转换并检查相对文件路径，不请求服务器")
    parser.add_argument("--structure-only", action="store_true", help="仅校验试卷结构和题目，不读取录音或上传")
    parser.add_argument("--publish-all", action="store_true", help="仅听力：忽略题目状态和人工核对，直接发布本批全部正式题目")
    args=parser.parse_args(argv)
    if args.structure_only and (args.kind != "papers" or args.preview):
        parser.error("--structure-only 仅用于 papers，请勿同时使用 --preview")
    if args.publish_all and args.kind != "listening":
        parser.error("--publish-all 仅用于 listening")
    if args.publish_all:
        print("注意：本批所有正式题目将按已发布处理，未核对的题也会对游客开放。", file=sys.stderr)
    if any(f.suffix.lower() != ".xlsx" for f in args.files):
        parser.error("仅支持 .xlsx 文件，未发送任何请求")
    for path in args.files:
        try:
            if args.structure_only:
                result = workbook(path)
                if not result.get("papers"):
                    raise ValueError("文件中没有试卷")
            else:
                result = send(args.url,args.kind,path,args.preview,publish_all=args.publish_all)
            counts = "，".join(f"{name} {len(result.get(k, []))}" for k,name in
                               (("materials","材料"),("analyses","精读"),("questions","题目"),("items","知识点"),("papers","试卷")))
            status = "结构校验（未检查媒体，未上传）" if args.structure_only else ("预览（未上传）" if args.preview else "已导入")
            print(f"{path.name}  {status}  {counts}")

        except (RuntimeError,BadZipFile,ValueError,OSError,URLError,ImportError,TypeError,KeyError) as exc:
            sys.exit(f"{path}: {exc}")


if __name__=="__main__":
    main()
