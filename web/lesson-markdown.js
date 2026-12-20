import { createTabs } from './components.js';

const languages = { python: 'Python', cpp: 'C++', java: 'Java', sql: 'SQL', js: 'JavaScript' };
const fence = /^```([\w+#.-]*)(?:\s+group=([\w.-]+))?\s*$/;
const listItem = /^(\d+[.)]|[-+*])\s+(.+)/;
const cells = line => line.replace(/^\||\|$/g, '').split('|').map(cell => cell.trim());

export function parseLesson(source) {
  const lines = source.replace(/\r\n?/g, '\n').split('\n');
  const blocks = [];
  const headingLevels = [];
  let index = 0;
  while (index < lines.length) {
    const line = lines[index++].trim();
    if (!line) continue;
    const code = line.match(fence);
    const heading = line.match(/^(#{1,6})\s+(.+)/);
    const item = line.match(listItem);
    if (code) {
      const [, lang, group] = code;
      const content = [];
      while (index < lines.length && lines[index].trim() !== '```') content.push(lines[index++]);
      index++;
      const example = { lang, text: content.join('\n') };
      const previous = blocks.at(-1);
      if (group && previous?.group === group) previous.examples.push(example);
      else blocks.push({ type: 'code', group, examples: [example] });
    } else if (heading) {
      const depth = heading[1].length;
      while (headingLevels.length && headingLevels.at(-1) >= depth) headingLevels.pop();
      headingLevels.push(depth);
      blocks.push({ type: 'h' + Math.min(6, headingLevels.length + 1), text: heading[2] });
    } else if (line.includes('|') && lines[index]?.includes('|') &&
        cells(lines[index].trim()).every(cell => /^:?-{3,}:?$/.test(cell))) {
      index++;
      const rows = [];
      while (lines[index]?.includes('|')) rows.push(cells(lines[index++].trim()));
      blocks.push({ type: 'table', headings: cells(line), rows });
    } else if (item) {
      const type = /^\d/.test(item[1]) ? 'ol' : 'ul';
      const last = blocks.at(-1);
      if (last?.type === type) last.items.push(item[2]);
      else blocks.push({ type, items: [item[2]] });
    } else {
      blocks.push(line.startsWith('> ') ? { type: 'blockquote', text: line.slice(2) } : { type: 'p', text: line });
    }
  }
  return blocks;
}

function inline(tag, text) {
  const node = document.createElement(tag);
  for (const part of text.split(/(`[^`\n]+`|\*\*[^*\n]+\*\*|\*[^*\n]+\*)/g)) {
    if (part.length < 3 || !['*', '`'].includes(part[0]) || !part.endsWith(part[0])) {
      node.append(part);
      continue;
    }
    const bold = part.startsWith('**');
    const span = document.createElement(part[0] === '`' ? 'code' : bold ? 'strong' : 'em');
    span.textContent = bold ? part.slice(2, -2) : part.slice(1, -1);
    node.append(span);
  }
  return node;
}

export function renderLesson(source) {
  const article = document.createElement('article');
  article.className = 'lesson-text';
  for (const block of parseLesson(source)) {
    if (block.type === 'code') {
      const items = block.examples.map(({ lang, text }) => {
        const content = document.createElement('pre');
        const code = document.createElement('code');
        code.textContent = text;
        content.append(code);
        const label = Object.hasOwn(languages, lang) ? languages[lang] : lang || 'Код';
        return { label, content };
      });
      article.append(createTabs('Язык примера', items));
    } else if (block.type === 'table') {
      const scroll = document.createElement('div');
      scroll.className = 'table-scroll';
      scroll.tabIndex = 0;
      const table = document.createElement('table');
      const header = table.createTHead().insertRow();
      for (const cell of block.headings) header.append(inline('th', cell));
      const body = table.createTBody();
      for (const cells of block.rows) {
        const row = body.insertRow();
        for (const cell of cells) row.append(inline('td', cell));
      }
      scroll.append(table);
      article.append(scroll);
    } else if (block.items) {
      const list = document.createElement(block.type);
      for (const item of block.items) list.append(inline('li', item));
      article.append(list);
    } else {
      article.append(inline(block.type, block.text));
    }
  }
  return article;
}
