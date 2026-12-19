// 問題集ファイルの Markdown を、アプリと同じパーサー（react-markdown が使う mdast + GFM）で解析して確かめる。
//   - 太字にならずに ** が文字として残る箇所 → エラー（終了コード 1）
//   - 解説などで選択肢を記号・番号で指しているように見える箇所 → 警告（目で確かめる。シャッフルで表示順が変わるため）
// 使い方: docker compose exec -T app node .claude/skills/create-exam-questions/scripts/check-markdown.mjs <ファイル>
import { readFileSync } from 'node:fs';
import { fromMarkdown } from 'mdast-util-from-markdown';
import { gfmFromMarkdown } from 'mdast-util-gfm';
import { gfm } from 'micromark-extension-gfm';

const path = process.argv[2];
if (!path) {
    console.error('使い方: node check-markdown.mjs <問題集ファイル>');
    process.exit(2);
}

const file = JSON.parse(readFileSync(path, 'utf8'));
const letterReference = [
    /選択肢\s*[A-Za-zＡ-Ｚア-エ0-9０-９]/,
    /(?<![A-Za-z0-9])[A-DＡ-Ｄ][)）]?\s*(が|は|も)\s*(正し|誤|正解|不正解)/,
    /(?<![ァ-ヶ])[アイウエ]\s*(が|は|も)\s*(正し|誤|正解|不正解)/,
    /[1-4１-４]\s*つ目の選択肢/,
    /(最初|最後|上|下)の選択肢/,
];

let errors = 0;
let warnings = 0;
for (const q of file.questions ?? []) {
    const texts = [
        ['body', q.body],
        ['explanation', q.explanation],
        ...(q.choices ?? []).flatMap((c) => [
            [`choices[${c.key}].body`, c.body],
            [`choices[${c.key}].explanation`, c.explanation],
        ]),
    ];
    for (const [where, text] of texts) {
        if (!text) continue;
        for (const left of unrenderedBold(text)) {
            console.log(`エラー\t${q.id}\t${where}\t太字にならず ** が残る: ${left.slice(0, 50)}`);
            errors++;
        }
        if (where.endsWith('explanation')) {
            for (const pattern of letterReference) {
                const m = text.match(pattern);
                if (m) {
                    console.log(`警告\t${q.id}\t${where}\t選択肢を記号で指していないか確認: 「${m[0]}」`);
                    warnings++;
                }
            }
        }
    }
}

console.log(`Markdown のチェック: エラー ${errors} 件、警告 ${warnings} 件（${(file.questions ?? []).length} 問）`);
process.exit(errors > 0 ? 1 : 0);

function unrenderedBold(markdown) {
    const tree = fromMarkdown(markdown, { extensions: [gfm()], mdastExtensions: [gfmFromMarkdown()] });
    const found = [];
    (function walk(node) {
        if (node.type === 'text' && node.value.includes('**')) found.push(node.value);
        if (node.type !== 'code' && node.type !== 'inlineCode') (node.children ?? []).forEach(walk);
    })(tree);

    return found;
}
