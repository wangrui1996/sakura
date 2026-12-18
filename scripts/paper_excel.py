"""Sakura 六表试卷解析。只负责 Excel 到 /import/papers 的数据转换。"""
import re
from pathlib import Path, PureWindowsPath

HEADERS = {
    "试卷信息": "配置项 配置值 说明",
    "试卷结构": "分段编号 考试科目 考试时长 题目分类 大题编号 大题名称 题型代码 预期题数 大题说明",
    "文字词汇": "大题编号 题号 题干 选项1 选项2 选项3 选项4 正确答案 中文解析 日文解析 配图 备注",
    "文法": "行类型 大题编号 材料编号 题号 材料正文／题干 选项1 选项2 选项3 选项4 正确答案 完整排序 中文解析 日文解析 配图 备注",
    "阅读": "行类型 大题编号 材料编号 题号 材料正文／题干 选项1 选项2 选项3 选项4 正确答案 中文解析 日文解析 配图 备注",
    "听力": "大题编号 题号 音频编号 开始时间 结束时间 题干 选项1 选项2 选项3 选项4 选项数量 正确答案 听力原文 中文解析 日文解析 配图 字幕文件 备注",
}
CATEGORIES = {"文字词汇": "vocab", "文法": "grammar", "阅读": "reading", "听力": "listening"}
# 对应 migrations/002_types.sql
LEVELS = {
    "vocab_reading": "12345", "vocab_spelling": "2345", "vocab_formation": "2",
    "vocab_context": "12345", "vocab_paraphrase": "12345", "vocab_usage": "1234",
    "grammar_form": "12345", "grammar_order": "12345", "grammar_text": "12345",
    "reading_short": "12345", "reading_medium": "12345", "reading_long": "13",
    "reading_integrated": "12", "reading_opinion": "12", "reading_info": "12345",
    "listening_task": "12345", "listening_point": "12345", "listening_summary": "123",
    "listening_utterance": "345", "listening_quick_response": "12345",
    "listening_integrated": "12",
}


def text(value):
    return "" if value is None else str(value).strip()


def require(ok, where, message):
    if not ok:
        raise ValueError(f"{where}：{message}")


def number(value, where, name):
    s = text(value)
    require(re.fullmatch(r"[0-9]{1,9}", s) and int(s) > 0, where, f"{name}应为正整数")
    return int(s)


def rows(book, name):
    it = iter(book[name].values)
    headers = [text(v) for v in next(it, ())]
    while headers and not headers[-1]:
        headers.pop()
    expected = HEADERS[name].split()
    require(sorted(headers) == sorted(expected), name, "请检查表头，所需列为 " + "、".join(expected))
    for i, values in enumerate(it, 2):
        if not any(text(v) for v in values):
            continue
        where = f"{name} 第{i}行"
        require(not any(text(v) for v in values[len(headers):]), where, "存在无表头的数据")
        require(not any(isinstance(v, str) and v.startswith("=") for v in values),
                where, "请使用文字或数字，不支持公式")
        yield where, dict(zip(headers, values))


def relative(root, value, where):
    name = text(value).replace("\\", "/")
    require(name and not Path(name).is_absolute() and not PureWindowsPath(name).drive
            and ".." not in Path(name).parts, where, f"请使用目录内的相对路径 {name}")
    path = (root / name).resolve()
    require(path.is_relative_to(root), where, f"资源超出目录 {name}")
    return Path(name)


def attachments(assets, directory, r, where):
    result = []
    for field, role in (("配图", "image"), ("字幕文件", "subtitle")):
        for line in text(r.get(field)).splitlines():
            if line.strip():
                file = relative(assets, line, where)
                result.append(dict(role=role, file=(directory / file).as_posix()))
    return result


def settings(book, root):
    conf = {}
    for loc, r in rows(book, "试卷信息"):
        name = text(r["配置项"])
        require(name in "试卷编码 试卷标题 试卷类型 考试等级 考试年份 考试月份 听力音频文件 资源目录 备注".split(),
                loc, f"未知配置项 {name}")
        require(name not in conf, loc, f"{name} 重复")
        conf[name] = text(r["配置值"])
    loc = "试卷信息"
    level = conf.get("考试等级", "").upper()
    kind = {"真题": "past", "模拟题": "mock", "past": "past", "mock": "mock"}.get(conf.get("试卷类型"))
    title = conf.get("试卷标题")
    require(re.fullmatch("N[1-5]", level) and kind and title, loc, "请检查等级、类型及标题")
    paper = dict(title=title, kind=kind, sections=[])
    for name, field, low, high in (("考试年份", "exam_year", 1000, 9999), ("考试月份", "exam_month", 1, 12)):
        if kind == "past" or conf.get(name):
            v = number(conf.get(name), loc, name)
            require(low <= v <= high, loc, f"{name}超出范围")
            paper[field] = v
    code = conf.get("试卷编码")
    if not code and kind == "past":
        code = f"{level}-{paper['exam_year']}{paper['exam_month']:02d}-PAST"
    require(code and len(code) <= 125 and not code.startswith("#"), loc, "请检查试卷编码，模拟题应填写唯一编码")
    paper["code"] = code
    # 保持旧版真题的外部编码，如 N2-201007-Q01。
    prefix = code[:-5] if kind == "past" and code.endswith("-PAST") else code
    directory = relative(root, conf.get("资源目录") or "assets", loc)
    source = relative(root, conf.get("听力音频文件") or "audio.mp3", loc)
    return level, paper, prefix, directory, source.as_posix()


def structure(book, level, paper):
    groups, sections = {}, {}
    current = None
    for loc, r in rows(book, "试卷结构"):
        sid = number(r["分段编号"], loc, "分段编号")
        title = text(r["考试科目"])
        duration = text(r["考试时长"])
        if sid != current:
            require(sid not in sections and title, loc, "分段须连续排列，并填写考试科目")
            section = dict(title=title, duration_seconds=60 * number(duration, loc, "考试时长"), groups=[])
            sections[sid] = section
            paper["sections"].append(section)
            current = sid
        else:
            require(not title or title == section["title"], loc, "同一分段的科目冲突")
            if duration:
                require(number(duration, loc, "考试时长") * 60 == section["duration_seconds"], loc, "时长冲突")
        cat, typ = text(r["题目分类"]), text(r["题型代码"])
        num = number(r["大题编号"], loc, "大题编号")
        name = text(r["大题名称"])
        require(cat in CATEGORIES and typ.startswith(CATEGORIES[cat] + "_")
                and level[1] in LEVELS.get(typ, ""), loc, f"{level} 的 {cat} 不支持 {typ}")
        require(name and (cat, num) not in groups, loc, "大题名称为空或大题重复")
        group = dict(label=f"問題{num}　{name}", instructions=text(r["大题说明"]), questions=[], item_nos=[])
        section["groups"].append(group)
        expected = number(r["预期题数"], loc, "预期题数") if text(r["预期题数"]) else None
        groups[cat, num] = (typ, group, expected)
    require(groups, "试卷结构", "需要至少一个大题")
    return groups


def parse_question(r, loc, typ, code, mid):
    audio = typ.startswith("listening_")
    count = number(r["选项数量"], loc, "选项数量") if audio else 4
    require(count in (3, 4), loc, "选项数量应为 3 或 4")
    if typ == "listening_quick_response":
        require(count == 3, loc, "即时应答应填 3 个选项")
    opts = [text(r[f"选项{i}"]) for i in range(1, 5)]
    require(not any(opts[count:]), loc, "选项数量之外仍有内容")
    require(audio or all(opts), loc, "笔试选项不完整")
    answer = number(r["正确答案"], loc, "正确答案")
    require(answer <= count, loc, "答案超出选项范围")
    stem = text(r.get("题干", r.get("材料正文／题干")))
    require(stem or mid, loc, "题干和材料不能同时为空")
    zh, ja = text(r["中文解析"]), text(r["日文解析"])
    order = text(r.get("完整排序"))
    if order:
        seq = re.split(r"[\s,，→、]+", order)
        require(typ == "grammar_order" and sorted(seq) == list("1234"), loc, "完整排序应为 1～4 的排列")
        slots = re.findall(r"[＿_]+|★", stem)
        require(len(slots) == 4 and slots.count("★") == 1 and seq[slots.index("★")] == str(answer),
                loc, "请核对四个空位、★位置、排序和答案")
        line = "顺序 " + "→".join(seq) + "。"
        if not zh.startswith(line):
            zh = (line + "\n" + zh).strip()
    q = dict(code=code, type_code=typ, choices=opts[:count], answer=answer,
             explanation="\n\n".join(x for x in [zh, ja] if x))
    if stem:
        q["stem"] = stem
    if mid:
        q["material_code"] = mid
    return q


def paper_workbook(book, path, parse_ms):
    """按试卷结构和各大题内的行顺序组卷。"""
    require(set(book.sheetnames) == set(HEADERS), "试卷", "工作表应为 " + "、".join(HEADERS))
    root = Path(path).resolve().parent
    level, paper, prefix, directory, source = settings(book, root)
    assets = (root / directory).resolve()
    groups = structure(book, level, paper)
    materials, questions, refs = {}, {}, {}
    used = set()
    section_ids = {id(g): i for i, s in enumerate(paper["sections"], 1) for g in s["groups"]}
    written = {section_ids[id(g)] for (cat, _), (_, g, _) in groups.items() if cat != "听力"}

    for cat in CATEGORIES:
        for loc, r in rows(book, cat):
            num = number(r["大题编号"], loc, "大题编号")
            require((cat, num) in groups, loc, f"试卷结构中找不到大题 {num}")
            typ, group, _ = groups[cat, num]
            media = attachments(assets, directory, r, loc)
            form = text(r.get("行类型", "题目"))
            require(form in ("材料", "续文", "题目"), loc, "行类型应为材料、续文或题目")
            key = text(r.get("材料编号"))
            mid = None
            if key:
                tag = "G" if cat == "文法" else "R"
                mid = f"{prefix}-{tag}{number(key, loc, '材料编号'):02d}"
            if form != "题目":
                require(mid, loc, "材料行和续文行需要材料编号")
                require(not any(text(r.get(k)) for k in ("题号", "正确答案", "选项1", "选项2", "选项3",
                            "选项4", "完整排序", "中文解析", "日文解析")), loc, "材料行不能填写题目字段")
                body = text(r["材料正文／题干"])
                require(body or media, loc, "材料正文与配图不能同时为空")
                if form == "材料":
                    require(mid not in materials, loc, "材料编号重复，追加正文请使用续文")
                    materials[mid] = dict(code=mid, content=body)
                    refs[mid] = (num, typ, [])
                else:
                    require(mid in refs and refs[mid][0] == num, loc, "续文必须关联同一大题的已有材料")
                    if body:
                        materials[mid]["content"] = (materials[mid]["content"] + "\n" + body).strip()
                if media:
                    materials[mid].setdefault("media", []).extend(media)
                continue

            item = text(r["题号"])
            require(re.fullmatch(r"\d+(?:-\d+)?", item) and item not in group["item_nos"], loc, "题号格式错误或重复")
            if cat == "听力":
                index = len(group["questions"]) + 1
                code = f"{prefix}-L{num}-{index:02d}"
                aid = number(r["音频编号"], loc, "音频编号")
                mid = f"{prefix}-A{aid:02d}"
                start, end, transcript = r["开始时间"], r["结束时间"], text(r["听力原文"])
                if mid in materials:
                    require(not any([text(start), text(end), transcript, media]), loc,
                            "共用录音段只在首次出现时填写时间、原文、配图和字幕")
                else:
                    begin, finish = parse_ms(start, loc), parse_ms(end, loc)
                    require(0 <= begin < finish, loc, "开始时间必须早于结束时间")
                    clip = dict(role="audio", file=source, start_ms=begin, end_ms=finish)
                    materials[mid] = dict(code=mid, title=f"聴解 {num}-{item.split('-')[0].zfill(2)}",
                                          transcript=transcript, media=[clip] + media)
            else:
                sid = section_ids[id(group)]
                base = prefix if len(written) == 1 else f"{prefix}-S{sid}"
                code = f"{base}-Q{item.zfill(2)}"
                if mid:
                    require(mid in refs and refs[mid][0] == num, loc, "请先填写同一大题的对应材料行")
                    refs[mid][2].append(item)
                if media:
                    # 每个问题只能绑定一份材料。有题目专属配图时复制公共正文并保留独立配图。
                    extra = code + "-IMG"
                    materials[extra] = dict(code=extra, title="", media=media)
                    if mid:
                        materials[extra].update(content=materials[mid]["content"],
                                                media=materials[mid].get("media", []) + media)
                    mid = extra
            require(code not in questions and len(code) <= 160, loc, "题号生成的编码重复或过长")
            questions[code] = parse_question(r, loc, typ, code, mid)
            group["questions"].append(code)
            group["item_nos"].append(item)
            if mid:
                used.add(mid)

    for mid, (num, typ, items) in refs.items():
        require(items, mid, "材料没有关联题目")
        label = f"問題{num}" if typ.startswith("grammar_") else ("情報検索" if typ == "reading_info" else "読解")
        span = items[0] if len(items) == 1 else items[0] + "～" + items[-1]
        materials[mid]["title"] = label + "　" + span
    for (cat, num), (_, group, expected) in groups.items():
        actual = len(group["questions"])
        require(actual and expected in (None, actual), f"{cat} 大题 {num}", f"预期 {expected or '至少1'} 题，实际 {actual} 题")
    ordered = [questions[code] for s in paper["sections"] for g in s["groups"] for code in g["questions"]]
    return dict(level=level, papers=[paper], questions=ordered, materials=[m for k, m in materials.items() if k in used])
