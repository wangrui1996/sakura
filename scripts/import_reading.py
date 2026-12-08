#!/usr/bin/env python3
"""Import Sakura reading Excel. Default: validate only; --apply: commit to PostgreSQL."""
import argparse
import os
from collections import Counter
from pathlib import Path

from openpyxl import load_workbook

TYPE_MAP = {
    'reading_short': 'reading_short',
    'reading_medium': 'reading_medium',
    'reading_long': 'reading_opinion',
    'reading_integrated': 'reading_integrated',
    'reading_information': 'reading_info',
    'reading_opinion': 'reading_opinion',
    'reading_info': 'reading_info',
}
REQUIRED = ('seq', 'part', 'unit', 'unit_seq', 'material_key', 'question_no',
            'level', 'type_code', 'title', 'text', 'stem', 'choice_1', 'choice_2',
            'choice_3', 'choice_4', 'correct_choice', 'explanation')


def string(value):
    return '' if value is None else str(value).strip()


def integer(value, field):
    try:
        number = int(value)
        if isinstance(value, bool) or float(value) != number or number < 1:
            raise ValueError
        return number
    except (ValueError, TypeError, OverflowError):
        raise ValueError(f'{field} 必须是正整数，实际值：{value!r}') from None


def read_excel(path):
    book = load_workbook(path, read_only=True, data_only=True)
    materials, questions = {}, []
    last_key, last_seq = None, 0
    try:
        rows = book['reading'].iter_rows(values_only=True)
        headers = [string(v) for v in next(rows)]
        if len(headers) != len(set(headers)):
            raise ValueError('表头有重复字段')
        missing = set(REQUIRED) - set(headers)
        if missing:
            raise ValueError(f'缺少字段：{sorted(missing)}')
        for line, values in enumerate(rows, 2):
            if not any(v is not None and v != '' for v in values):
                continue
            row = dict(zip(headers, values))
            try:
                seq = integer(row['seq'], 'seq')
                no = integer(row['question_no'], 'question_no')
                key = string(row['material_key'])
                level = string(row['level'])
                kind = TYPE_MAP[string(row['type_code'])]
                title, body = string(row['title']), string(row['text'])
                stem, explanation = string(row['stem']), string(row['explanation'])
                options = [string(row[f'choice_{i}']) for i in range(1, 5)]
                correct = integer(row['correct_choice'], 'correct_choice')
                if seq <= last_seq or not key or level != 'N2':
                    raise ValueError('seq 必须递增，material_key 非空，level 必须为 N2')
                if not stem or not explanation or not all(options) or len(set(options)) != 4 or correct > 4:
                    raise ValueError('题干/解析缺失、选项为空或重复，或答案不在 1–4 范围内')
                if key != last_key:
                    if key in materials or no != 1 or not title or not body:
                        raise ValueError('同一文章必须连续，首题须为 1 且包含标题和正文')
                    materials[key] = dict(title=title, body=body, level=level, kind=kind, count=0)
                m = materials[key]
                if (level, kind) != (m['level'], m['kind']) or (title and title != m['title']):
                    raise ValueError('同一文章的等级、题型或标题不一致')
                if key == last_key and body:
                    raise ValueError('正文只能出现在文章首题')
                if no != m['count'] + 1:
                    raise ValueError('文章内题号必须连续')
                m['count'] += 1
                questions.append(dict(key=key, seq=seq, no=no, level=level, kind=kind,
                    stem=stem, explanation=explanation, options=options, correct=correct,
                    part=string(row['part']), unit=string(row['unit']), unit_seq=string(row['unit_seq'])))
                last_key, last_seq = key, seq
            except (ValueError, KeyError) as exc:
                raise ValueError(f'Excel 第 {line} 行：{exc}') from exc
    finally:
        book.close()
    if not questions:
        raise ValueError('工作表没有题目')
    return materials, questions


def import_data(dsn, materials, questions, source, publish):
    import psycopg
    from psycopg.types.json import Jsonb

    created_m = created_q = skipped = 0
    with psycopg.connect(dsn) as conn:
        with conn.cursor() as cur:
            # 同一导入来源串行执行；无需增加数据库表或字段。
            cur.execute('SELECT pg_advisory_xact_lock(hashtextextended(%s, 0))', (source,))
            for level, kind in sorted({(q['level'], q['kind']) for q in questions}):
                cur.execute('SELECT 1 FROM level_question_types WHERE level=%s AND type_code=%s', (level, kind))
                if cur.fetchone() is None:
                    raise ValueError(f'数据库不支持题型：{level}/{kind}')

            cur.execute('''SELECT id, material_id, level, type_code, prompt, explanation,
                                  presentation->'import'->>'material_key',
                                  presentation->'import'->>'question_no'
                           FROM questions WHERE presentation->'import'->>'source'=%s''', (source,))
            existing, material_ids = {}, {}
            expected = {(q['key'], str(q['no'])) for q in questions}
            for qid, mid, level, kind, prompt, explanation, key, no in cur.fetchall():
                if not key or not no or mid is None or (key, no) in existing:
                    raise ValueError('数据库中存在重复或不完整的导入标识')
                if (key, no) not in expected:
                    raise ValueError(f'数据库已有、但 Excel 中缺少的题目：{key}/{no}')
                if key in material_ids and material_ids[key] != mid:
                    raise ValueError(f'已有材料关联冲突：{key}')
                material_ids[key] = mid
                existing[key, no] = (qid, level, kind, prompt, explanation)

            for key, m in materials.items():
                content = [{'type': 'text', 'format': 'html', 'text': m['body']}]
                if key in material_ids:
                    cur.execute('SELECT title, content FROM materials WHERE id=%s', (material_ids[key],))
                    if cur.fetchone() != (m['title'], content):
                        raise ValueError(f'已有材料内容发生变化：{key}；停止导入，避免覆盖历史题库')
                else:
                    cur.execute('INSERT INTO materials(title, content) VALUES (%s, %s) RETURNING id',
                                (m['title'], Jsonb(content)))
                    material_ids[key] = cur.fetchone()[0]
                    created_m += 1

            for q in questions:
                key = (q['key'], str(q['no']))
                options = [(i, v, i == q['correct']) for i, v in enumerate(q['options'], 1)]
                if key in existing:
                    qid, *old = existing[key]
                    cur.execute('SELECT source_no, content, is_correct FROM question_options WHERE question_id=%s ORDER BY source_no', (qid,))
                    if old != [q['level'], q['kind'], q['stem'], q['explanation']] or cur.fetchall() != options:
                        raise ValueError(f'已有题目发生变化：{key}；停止导入，避免影响历史作答')
                    skipped += 1
                    continue
                presentation = {'import': {'source': source, 'material_key': q['key'],
                    'question_no': q['no'], 'seq': q['seq'], 'part': q['part'],
                    'unit': q['unit'], 'unit_seq': q['unit_seq']}}
                cur.execute('''INSERT INTO questions(level, type_code, material_id, prompt, explanation, presentation, status)
                               VALUES (%s,%s,%s,%s,%s,%s,'draft') RETURNING id''',
                            (q['level'], q['kind'], material_ids[q['key']], q['stem'], q['explanation'], Jsonb(presentation)))
                qid = cur.fetchone()[0]
                cur.executemany('''INSERT INTO question_options(question_id, source_no, content, is_correct)
                                   VALUES (%s,%s,%s,%s)''', [(qid, *o) for o in options])
                if publish:
                    cur.execute("UPDATE questions SET status='published' WHERE id=%s", (qid,))
                created_q += 1
        # psycopg connection context commits on successful exit, rolls back on any exception.
    print(f'导入成功：新增材料 {created_m}，新增题目 {created_q}，新增选项 {created_q*4}，跳过已有题目 {skipped}')


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('excel', type=Path)
    parser.add_argument('--apply', action='store_true', help='实际写入数据库，默认仅校验 Excel')
    parser.add_argument('--draft', action='store_true', help='新题保留草稿，不发布')
    parser.add_argument('--source', default='n2-reading-practice', help='稳定题库来源标识，重复导入时须保持一致')
    args = parser.parse_args()
    materials, questions = read_excel(args.excel)
    print(f'校验通过：{len(materials)} 篇材料，{len(questions)} 道题，{len(questions)*4} 个选项')
    print(dict(Counter(q['kind'] for q in questions)))
    if args.apply:
        dsn = os.getenv('DATABASE_URL')
        if not dsn:
            parser.error('请设置 DATABASE_URL')
        import_data(dsn, materials, questions, args.source, not args.draft)
    else:
        print('仅校验，未连接数据库。添加 --apply 执行导入。')


if __name__ == '__main__':
    main()
