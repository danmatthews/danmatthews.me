import {createHighlighter} from 'shiki';
import {readFile} from 'node:fs/promises';

const themes = await Promise.all(['light', 'dark'].map(async mode => JSON.parse(await readFile(new URL(`../../graphein/resources/phiki-themes/tailwind-${mode}.json`, import.meta.url), 'utf8'))));
let input = '';
for await (const chunk of process.stdin) input += chunk;
const blocks = JSON.parse(input);
const highlighter = await createHighlighter({themes, langs: []});
const escape = value => value.replaceAll('&', '&amp;').replaceAll('"', '&quot;').replaceAll('<', '&lt;').replaceAll('>', '&gt;');
const output = [];
for (const {code, lang} of blocks) {
    let language = lang || 'text';
    try { await highlighter.loadLanguage(language); } catch { language = 'text'; }
    const tokens = highlighter.codeToTokensWithThemes(code.replace(/\n$/, ''), {lang: language, themes: {light: themes[0].name, dark: themes[1].name}});
    const {fg, bg} = highlighter.getTheme(themes[0].name);
    const lines = tokens.map((line, i) => `<span class="line"><span class="line-number" style="min-width:${String(tokens.length).length}ch">${i + 1}</span>${line.map(token => `<span class="token" style="color:${token.variants.light.color};--phiki-dark-color:${token.variants.dark.color}">${escape(token.content)}</span>`).join('')}</span>`).join('\n');
    output.push(`<pre class="phiki" data-language="${escape(lang)}" style="color:${fg || '#0f172a'};background-color:${bg || '#fff'}"><code>${lines}</code></pre>\n`);
}
process.stdout.write(JSON.stringify(output));
