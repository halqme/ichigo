// Renders a translation as Markdown with its Mermaid diagrams. The text
// comes from a model and may hold any HTML, and this page can call Go, so
// everything shown is sanitized.
import DOMPurify from "dompurify";
import { marked } from "marked";

// Links open in the default browser (mygo's handler for target=_blank)
// rather than taking the app's window away.
DOMPurify.addHook("afterSanitizeAttributes", (node) => {
  if (node.tagName === "A" && node.hasAttribute("href")) {
    node.setAttribute("target", "_blank");
    node.setAttribute("rel", "noopener noreferrer");
  }
});

/** Shows md in el as HTML; Mermaid blocks stay code until renderDiagrams. */
export function renderMarkdown(el: HTMLElement, md: string) {
  const html = marked.parse(md, { async: false, gfm: true });
  el.innerHTML = DOMPurify.sanitize(html);
}

const dark = matchMedia("(prefers-color-scheme: dark)");
let mermaid: Promise<typeof import("mermaid").default> | undefined;
let ids = 0;

/** Replaces the Mermaid code blocks in el by their diagrams. */
export async function renderDiagrams(el: HTMLElement) {
  const blocks = [...el.querySelectorAll<HTMLElement>("pre > code.language-mermaid")];
  if (blocks.length === 0) return;
  // Mermaid is large: load it the first time a diagram shows.
  mermaid ??= import("mermaid").then(({ default: m }) => m);
  const m = await mermaid;
  m.initialize({
    startOnLoad: false,
    securityLevel: "strict",
    // Labels as SVG text: HTML labels sit in <foreignObject>, which the
    // sanitizer below removes.
    htmlLabels: false,
    // A diagram that does not parse stays code, without Mermaid's error
    // picture.
    suppressErrorRendering: true,
    theme: dark.matches ? "dark" : "default",
    fontFamily: getComputedStyle(el).fontFamily,
  });
  for (const code of blocks) {
    const pre = code.parentElement!;
    const source = code.textContent ?? "";
    if (!pre.isConnected) return; // el was rendered again meanwhile
    try {
      if (!(await m.parse(source, { suppressErrors: true }))) continue;
      const { svg } = await m.render(`diagram-${++ids}`, source);
      const figure = document.createElement("figure");
      figure.className = "diagram";
      figure.innerHTML = DOMPurify.sanitize(svg, {
        USE_PROFILES: { svg: true, svgFilters: true, html: true },
        ADD_TAGS: ["style"],
      });
      if (pre.isConnected) pre.replaceWith(figure);
    } catch {
      // Left as code, as a diagram that does not parse.
    }
  }
}
