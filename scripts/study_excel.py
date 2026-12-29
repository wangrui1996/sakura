"""教材和阅读单表解析。只生成 API 数据，不连接数据库。"""
import re
LEVELS = {f'N{i}' for i in range(1, 6)}
RELATED = dict(zip(['近义词','反义词','关联词','同音词','惯用表达','派生词'],
                   ['synonym','antonym','related','homophone','idiom','derivative']))
READING = {'reading_short','reading_medium','reading_long','reading_integrated','reading_opinion','reading_info'}


def require(ok, msg):
    if not ok:
        raise ValueError(msg)


def txt(v):
    return '' if v is None else str(v).replace('\r\n','\n').replace('\r','\n').strip()


def needed(v, field):
    s = txt(v)
    require(s, f'{field} 不能为空')
    return s


def number(v):
    s = txt(v)
    require(re.fullmatch(r'[0-9]+', s) and int(s)>0, f'无效正整数: {s!r}')
    return int(s)


def rows(w, name, fields, header=3):
    require(name in w.sheetnames, f'缺少工作表 {name}')
    it = w[name].iter_rows(min_row=header, values_only=True)
    keys = [txt(v) for v in next(it, ())]
    require(len(set(k for k in keys if k)) == sum(bool(k) for k in keys), f'{name} 表头重复')
    require(set(fields)<=set(keys), f'{name} 缺列 {set(fields)-set(keys)}')
    for i, row in enumerate(it, header+1):
        if any(txt(v) for v in row):
            yield dict(zip(keys,row)), f'{name}:{i}'


def lines(v):
    return [s.strip() for s in txt(v).split('\n') if s.strip()]


def groups(v):
    return [lines(s) for s in re.split(r'\n\s*\n',txt(v)) if s.strip()]


def label(line):
    a, sep, b = line.partition('：')
    require(sep and b.strip(), f'无法解析标签行 {line!r}')
    return a.strip(), b.strip()


def examples(v):
    out=[]
    for g in groups(v):
        item={}
        for l in g:
            k,val=label(l)
            if k=='校对': continue
            fields={'日':'ja','中':'zh','读音':'reading','来源':'source'}
            require(k in fields and fields[k] not in item, f'例句标签错误 {l}')
            item[fields[k]]=val
        require(item.get('ja') and item.get('zh'), f'例句缺日文或中文 {g}')
        out.append(item)
    return out


def related(v):
    out=[]
    for g in groups(v):
        kind,word=label(g[0]); require(kind in RELATED, f'未知关联类型 {kind}')
        item={'type':RELATED[kind],'word':word}
        for l in g[1:]:
            k,val=label(l); fields={'读音':'reading','声调':'accent','词性':'part_of_speech','释义':'meaning','原词':'origin'}
            require(k in fields and fields[k] not in item, f'关联词标签错误 {l}')
            item[fields[k]]=val
        out.append(item)
    return out


def options(v):
    out=[]
    for n,l in enumerate(lines(v),1):
        m=re.fullmatch(r'([1-4])[.．、]\s*(.+)',l)
        require(m and int(m[1])==n, f'选项编号或格式错误 {l!r}')
        out.append(m[2].strip())
    return out


def question(key, pos, level, typ, prompt, opts, correct, explanation, material=None, refs=(), meta=None, review=''):
    require(len(opts)==4 and len(set(opts))==4 and all(opts), f'{key}: 必须有四个非空且不重复的选项')
    require(1<=correct<=4, f'{key}: 答案不在1–4')
    return dict(key=key,position=pos,level=level,type_code=typ,prompt=needed(prompt,key+' 题干'),options=opts,correct=correct,
                explanation=needed(explanation,key+' 解析'),material=material,refs=list(refs),presentation=meta or {},review=review)


def unique_put(d,k,v):
    require(k not in d, f'重复编码 {k}');d[k]=v


def parse_unit(w, skill):
    info={txt(r[0]):r[1] for r in w['单元说明'].iter_rows(min_row=4,values_only=True) if r[0] is not None}
    level=needed(info.get('等级'),'等级'); pos=number(info.get('单元顺序'))
    require(level in LEVELS and txt(info.get('学习类型')).startswith(skill), '单元等级或类型不符')
    unit=dict(level=level,skill=skill,position=pos,title=needed(info.get('单元标题'),'单元标题'),description=txt(info.get('单元说明')))
    items={}; mats={}; qs=[]; answers={}
    vocab=skill=='vocabulary'
    if vocab:
        fields=['编号','单词','读音','声调／词性','中文释义','例句（日文／中文）','关联词及惯用表达','补充信息','校对状态']
        for r,loc in rows(w,'词汇学习',fields):
            k=needed(r['编号'],loc); require(re.fullmatch(r'\d{4,}',k),loc+' 编号应为含前导零的文本')
            a=lines(r['声调／词性']); require(1<=len(a)<=2,loc+' 声调词性格式错误')
            content={'examples':examples(r['例句（日文／中文）']),'related_words':related(r['关联词及惯用表达']),'notes':[],'variants':[]}
            for l in lines(r['补充信息']):
                t,v=label(l)
                if t=='原词': content['origin']=v
                elif t=='其他写法': content['variants'].extend(s.strip() for s in v.split('／') if s.strip())
                elif t=='说明': content['notes'].append(v)
                else: raise ValueError(loc+' 未知补充标签 '+t)
            unique_put(items,k,dict(source_no=k,position=len(items)+1,word=needed(r['单词'],loc),reading=txt(r['读音']),accent=a[0] if len(a)==2 else '',part_of_speech=a[-1],meaning=needed(r['中文释义'],loc),content=content))
        af=['题目编码','正确选项','正确答案','中文解析','词汇编号','来源／校对']
        sheets=[('单元选择题',None)]
    else:
        fields=['编号','顺序','语法','读音','中文含义','接续','说明','例句（日／中／来源）','注意事项']
        for r,loc in rows(w,'语法学习',fields):
            k=needed(r['编号'],loc);require(re.fullmatch(r'\d{3,}',k),loc+' 编号应为含前导零的文本')
            content=dict(connections=lines(r['接续']),explanation=needed(r['说明'],loc),examples=examples(r['例句（日／中／来源）']),notes=lines(r['注意事项']))
            unique_put(items,k,dict(source_no=k,position=number(r['顺序']),pattern=needed(r['语法'],loc),reading=txt(r['读音']),meaning=needed(r['中文含义'],loc),content=content))
        af=['题目编码','正确选项','正确内容','中文解析','关联语法编号','题型编码','校对状态','完整排列']
        sheets=[('语法选择题','grammar_form'),('句子排序题','grammar_order'),('篇章语法题','grammar_text')]
        if '篇章材料' in w.sheetnames:
            for r,loc in rows(w,'篇章材料',['材料编码','标题（整理用）','日文正文']):
                unique_put(mats,needed(r['材料编码'],loc),dict(title=txt(r['标题（整理用）']),content=[{'type':'text','text':needed(r['日文正文'],loc)}]))
    for r,loc in rows(w,'答案解析',af): unique_put(answers,needed(r['题目编码'],loc),r)
    for sheet,typ in sheets:
        if sheet not in w.sheetnames and not vocab and typ!='grammar_form': continue
        seq='练习顺序' if vocab else '顺序'
        fields=['题目编码',seq,'原题号','题干','选项（1–4）']+(['★位置'] if typ=='grammar_order' else ['材料编码'] if typ=='grammar_text' else [])
        for r,loc in rows(w,sheet,fields):
            k=needed(r['题目编码'],loc);require(k in answers,loc+' 找不到答案 '+k);a=answers.pop(k)
            if vocab:
                t={'R':'vocab_reading','M':'vocab_context'}.get(k[:1]); require(t,loc+' 未知题目编码')
            else:
                t=typ; require(txt(a['题型编码'])==t,loc+' 题型与答案表不一致')
            opts=options(r['选项（1–4）']); correct=number(a['正确选项']); require(correct<=len(opts),loc+' 答案越界')
            require(opts[correct-1]==txt(a['正确答案' if vocab else '正确内容']),loc+' 答案内容不一致')
            refs=re.split(r'[、,，/／;；\s]+',txt(a['词汇编号' if vocab else '关联语法编号'])) if txt(a['词汇编号' if vocab else '关联语法编号']) else []
            require(set(refs)<=items.keys() and len(set(refs))==len(refs),loc+' 关联知识点不存在或重复')
            meta={'source_no':txt(r['原题号'])}
            if typ=='grammar_order':
                star=number(r['★位置']); order=[int(n) for n in re.findall(r'\d+',txt(a['完整排列']))]
                require(1<=star<=4 and sorted(order)==[1,2,3,4] and order[star-1]==correct,loc+' 排列或★答案不一致')
                require(txt(r['题干']).count('★')==1,loc+' 题干缺少唯一★')
                meta['star_position']=star # 不在公开 presentation 保存完整正确排列
            if not vocab: meta['section']=txt(r.get('大题'));meta['origin']=txt(r.get('题目来源'))
            mat=txt(r.get('材料编码')) or None
            require((typ!='grammar_text' or mat) and (not mat or mat in mats),loc+' 材料关联错误')
            qs.append(question(k,number(r[seq]),level,t,r['题干'],opts,correct,a['中文解析'],mat,refs,meta,txt(a['来源／校对' if vocab else '校对状态'])))
    require(not answers, f'存在未匹配答案 {list(answers)}')
    require(items and qs,'单元必须有知识点和题目')
    require(sorted(x['position'] for x in items.values())==list(range(1,len(items)+1)), '知识点顺序不连续')
    return dict(unit=unit,level=level,skill=skill,items=items,materials=mats,questions=qs)


def analysis_entry(code, value, loc):
    content = needed(value, loc+' 精读')
    require(len(code.encode()) <= 160, loc+' 编码过长')
    require('<blockquote>' in content and '</blockquote>' in content,
            loc+' 需要用 blockquote 包裹精读解析')
    return dict(material_code=code, content=content)


def parse_analyses(book):
    entries = {}
    levels = set()
    for r, loc in rows(book, 'reading_analysis', ['material_key', 'analysis'], header=1):
        key = needed(r['material_key'], loc)
        level = txt(r.get('level'))
        if not level and re.match(r'^N[1-5]R', key):
            level = key[:2]
        require(level in LEVELS, loc+' 请填写 level 或使用 N3R0001 形式的材料编号')
        levels.add(level)
        code = f'{level}/reading/m/{key}'
        require(code not in entries, loc+' 材料重复 '+key)
        entries[code] = analysis_entry(code, r['analysis'], loc)
    require(len(levels)==1 and entries, '精读文件必须是单一等级且非空')
    return dict(level=levels.pop(), analyses=list(entries.values()))


def parse_reading(w):
    analyses = {}
    mats={}; qs=[]; levels=set(); titles={}; keys=set()
    fields=['seq','material_key','question_no','level','type_code','title','text','stem','choice_1','choice_2','choice_3','choice_4','correct_choice','explanation']
    for r,loc in rows(w,'reading',fields,header=1):
        level=needed(r['level'],loc);require(level in LEVELS,loc+' 等级错误');levels.add(level)
        typ=txt(r['type_code']);typ='reading_info' if typ=='reading_information' else typ
        require(typ in READING,loc+' 未知阅读题型 '+typ)
        mat=needed(r['material_key'],loc); title=txt(r['title']);body=txt(r['text']); n=number(r['question_no']);key=f'{mat}:{n}'
        require(key not in keys,loc+' 重复题目 '+key);keys.add(key)
        require(mat not in titles or titles[mat]==title,loc+' 同一文章标题不一致');titles[mat]=title
        if body:
            # 原版包含受控 HTML；保留标签、实体、换行，不二次转义。
            block={'type':'html' if re.search(r'<[a-zA-Z][^>]*>',body) else 'text','text':body}
            item=dict(title=title,content=[block]);require(mat not in mats or mats[mat]==item,loc+' 同一文章正文不一致');mats[mat]=item
        if txt(r.get('analysis')):
            require(mat not in analyses, loc+' 同一材料精读只能填写一次')
            analyses[mat] = analysis_entry(f'{level}/reading/m/{mat}',r['analysis'],loc)
        opts=[needed(r[f'choice_{i}'],loc) for i in range(1,5)]
        m=re.match(r'^正确答案[：:]\s*([1-4])',txt(r['explanation']))
        require(not m or int(m[1])==number(r['correct_choice']),loc+' 解析标注的答案与正确选项不一致')
        meta={'source_no':str(n),'source_seq':number(r['seq']),'material_key':mat,'part':txt(r.get('part')),'unit':txt(r.get('unit')),'unit_seq':txt(r.get('unit_seq')),'origin':txt(r.get('origin'))}
        qs.append(question(key,number(r['seq']),level,typ,r['stem'],opts,number(r['correct_choice']),r['explanation'],mat,meta=meta,review=txt(r.get('note'))))
    require(len(levels)==1 and qs,'阅读文件必须是单一等级且非空')
    require(all(q['material'] in mats for q in qs),'存在缺正文的材料')
    return dict(unit=None,level=next(iter(levels)),skill='reading',analyses=list(analyses.values()),items={},materials=mats,questions=qs)


def needs_review(q):
    """需要人工核对的题目先保持 draft，其余题目直接发布。"""
    review = txt(q.get('review'))
    if not review:
        return False
    if q.get('type_code', '').startswith('reading_'):
        # 阅读表中的 note 非空通常代表原文缺失、补全或版面重建。
        return True
    return bool(re.search(
        r'需核对|待核原页|待核查|建议核|建议抽查|待核验|不确定|不確実|欠落|補完|重建|核原页|核对原页|要原本确认|要原本確認',
        review,
        re.I,
    ))



def convert(book, kind):
    """识别专用模板；其他模板交回原通用解析器。"""
    if kind == 'reading-analysis':
        return parse_analyses(book)
    templates = {'词汇学习':'vocabulary', '语法学习':'grammar', 'reading':'reading'}
    found = [v for k,v in templates.items() if k in book.sheetnames]
    if not found:
        require(kind != 'reading', '缺少 reading 工作表')
        return None
    require(len(found)==1, '请在一个工作簿中仅放一种教材')
    skill = found[0]
    require(kind==skill or (skill=='reading' and kind=='questions'),
            f'工作簿类型为 {skill}，请检查导入命令')
    data = parse_reading(book) if skill=='reading' else parse_unit(book, skill)
    level,unit = data['level'],data['unit']
    prefix = f'{level}/{skill}' + (f"/{unit['position']}" if unit else '')
    questions = sorted(data['questions'],key=lambda q:q['position'])
    require([q['position'] for q in questions]==list(range(1,len(questions)+1)), '全局题号应从 1 开始且连续')
    require(len({q['key'] for q in questions})==len(questions), '题目编码重复')
    require(set(data['materials'])=={q['material'] for q in questions if q['material']}, '材料关联错误')
    materials = {k:f'{prefix}/m/{k}' for k in data['materials']}
    out = dict(level=level,materials=[dict(code=materials[k],**v) for k,v in data['materials'].items()], questions=[])
    if data.get('analyses'):
        out['analyses'] = data['analyses']
    links = {k:[] for k in data['items']}
    published = []
    seen = {}
    for q in questions:
        key = q['key']
        code = f'{prefix}/q/{key}'
        mat = q['material']
        meta = q['presentation']
        if skill=='reading':
            last=seen.get(mat,0)
            require(int(meta['source_no'])==last+1, key+' 文章内题号不连续')
            seen[mat]=last+1
        draft = needs_review(q)
        row = dict(code=code, type_code=q['type_code'], material_code=materials.get(mat,''),
                   stem=q['prompt'], choices=q['options'], answer=q['correct'],
                   presentation=meta, explanation=q['explanation'], status='draft' if draft else 'published')
        if skill=='reading':
            row['practice_position']=q['position']
        out['questions'].append(row)
        if not draft:
            published.append(code)
            for ref in q['refs']:
                links[ref].append(code)
    if unit:
        out['unit']=dict(code=prefix,title=unit['title'],description=unit['description'],sort_order=unit['position'])
        out['items']=[]
        for k,item in data['items'].items():
            obj=dict(item,questions=links[k])
            obj['code']=obj.pop('source_no')
            obj['sort_order']=obj.pop('position')
            if 'pattern' in obj:
                obj['grammar']=obj.pop('pattern')
            out['items'].append(obj)
        if published:
            out['unit_questions']=published
    for entry in out['materials']+out['questions']:
        require(len(entry['code'].encode())<=160,'编码过长 '+entry['code'])
    pending=[q['key'] for q in questions if needs_review(q)]
    print(f'{prefix}  计划发布 {len(published)} 题，草稿 {len(pending)} 题')
    if pending:
        print('待核对题号',', '.join(pending))
    return out
