// Renders design canvas artboards (.dc.html) locally, to check them before
// they are published. This is a small stand-in for the canvas runtime: it
// supports holes, sc-if, sc-for, dc-import and onClick, and nothing else.
//
// Usage: node preview.mjs <canvas-dir> <outdir> [Artboard ...]
//   canvas-dir  folder that holds project/*.dc.html. Include the components
//               that the artboards import (SiteHeader, SiteHeaderSignedOut).
//   Artboard    names without .dc.html. Default: every artboard in the folder.
//
// Environment:
//   SHOT_DEPS  folder that contains node_modules/playwright-core. Keep it
//              outside the repo (for example the session scratchpad).
//   CHROME     Chrome executable. Default: macOS Google Chrome.
//
// Writes <outdir>/<Artboard>.png and prints each artboard's content height at
// its own width, its width at 390px, and any errors. Exits 1 on errors.
import { createRequire } from "node:module";
import fs from "node:fs";
import path from "node:path";

const [canvasDir, outDir, ...wanted] = process.argv.slice(2);
if (!canvasDir || !outDir) {
  console.error("usage: node preview.mjs <canvas-dir> <outdir> [Artboard ...]");
  process.exit(2);
}
const deps = process.env.SHOT_DEPS;
if (!deps) {
  console.error("set SHOT_DEPS to a folder with node_modules/playwright-core");
  process.exit(2);
}
const { chromium } = createRequire(path.join(path.resolve(deps), "x.js"))("playwright-core");
const chrome =
  process.env.CHROME ?? "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome";

const project = path.join(canvasDir, "project");
const ext = ".dc.html";
const names = wanted.length
  ? wanted
  : fs.readdirSync(project).filter((f) => f.endsWith(ext)).map((f) => f.slice(0, -ext.length));

function parse(name) {
  const source = fs.readFileSync(path.join(project, name + ext), "utf8");
  const part = (re) => re.exec(source)?.[1] ?? "";
  const props = part(/data-props='([^']*)'/).replaceAll("&#39;", "'").replaceAll("&amp;", "&");
  return {
    helmet: part(/<helmet>([\s\S]*?)<\/helmet>/),
    body: part(/<x-dc>([\s\S]*)<\/x-dc>/).replace(/<helmet>[\s\S]*?<\/helmet>/, ""),
    script: part(/<script[^>]*data-dc-script[^>]*>([\s\S]*?)<\/script>/),
    size: (props ? JSON.parse(props).$preview : null) ?? { width: 1280, height: 900 },
  };
}

function inlineImports(html) {
  return html.replace(/<dc-import\b[^>]*\bname="([\w.-]+)"[^>]*>[\s\S]*?<\/dc-import>/g, (_, name) =>
    inlineImports(parse(name).body),
  );
}

// Runs in the page, after the artboard's own Component class.
const runtime = `
const template = document.querySelector("#template").innerHTML;
const component = new Component();
const hole = /{{\\s*(.*?)\\s*}}/g;
function get(key, scope) {
  if (key === "true" || key === "false") return key === "true";
  const value = key.split(".").reduce((at, k) => at?.[k], scope);
  if (value === undefined) throw new Error("no value for {{" + key + "}}");
  return value;
}
function walk(node, scope) {
  for (const child of [...node.childNodes]) {
    if (child.nodeType === 3) {
      child.data = child.data.replace(hole, (_, key) => get(key, scope));
      continue;
    }
    if (child.nodeType !== 1) continue;
    const read = (attr) => get(child.getAttribute(attr).replace(/[{}\\s]/g, ""), scope);
    if (child.localName === "sc-if") {
      if (read("value")) {
        walk(child, scope);
        child.replaceWith(...child.childNodes);
      } else child.remove();
      continue;
    }
    if (child.localName === "sc-for") {
      const rows = read("list").flatMap((item, $index) => {
        const row = child.cloneNode(true);
        walk(row, { ...scope, $index, [child.getAttribute("as")]: item });
        return [...row.childNodes];
      });
      child.replaceWith(...rows);
      continue;
    }
    for (const attr of [...child.attributes]) {
      if (attr.name === "onclick") {
        const handler = read("onclick");
        child.removeAttribute("onclick");
        child.addEventListener("click", handler);
      } else child.setAttribute(attr.name, attr.value.replace(hole, (_, key) => get(key, scope)));
    }
    walk(child, scope);
  }
}
function draw() {
  const root = document.querySelector("#root");
  root.innerHTML = template;
  walk(root, component.renderVals());
}
draw();`;

function page({ helmet, body, script }) {
  return `<!doctype html><meta charset="utf-8">${helmet}
<template id="template">${inlineImports(body)}</template><div id="root"></div>
<script>class DCLogic {
  props = {};
  setState(next) { Object.assign(this.state, next); draw(); }
}
${script}
${runtime}</script>`;
}

fs.mkdirSync(outDir, { recursive: true });
const browser = await chromium.launch({ executablePath: chrome });
let failed = false;

async function shoot(name) {
  const artboard = parse(name);
  const { width, height } = artboard.size;
  const errors = [];
  // Lay out in a short window, or a too-tall frame would hide its real height.
  const tab = await browser.newPage({ viewport: { width, height: Math.min(height, 720) } });
  tab.on("pageerror", (error) => errors.push(error.message));
  await tab.setContent(page(artboard), { waitUntil: "networkidle" });
  const content = await tab.evaluate(() =>
    Math.ceil(document.querySelector("#root").getBoundingClientRect().height),
  );
  await tab.setViewportSize({ width, height: Math.max(content, height) });
  await tab.screenshot({ path: path.join(outDir, `${name}.png`) });
  await tab.setViewportSize({ width: 390, height: 844 });
  const phone = await tab.evaluate(() => document.documentElement.scrollWidth);
  await tab.close();
  if (content > height) errors.push(`content is ${content}px tall but the frame is ${height}px`);
  if (errors.length) failed = true;
  console.log(`${name}: frame ${width}x${height}, content ${content}, at 390px ${phone}`);
  for (const error of errors) console.log(`  ERROR ${error}`);
}

const queue = [...names];
await Promise.all(
  Array.from({ length: 6 }, async () => {
    for (let name = queue.shift(); name; name = queue.shift()) await shoot(name);
  }),
);
await browser.close();
process.exit(failed ? 1 : 0);
