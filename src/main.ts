// The page shows the text the user types and its translation. Everything
// else — languages, settings, running the translation — is the native
// window's: the page tells Go what was typed and paints what Go sends.
import { Editor, events, type Output } from "./mygo";
import { renderDiagrams, renderMarkdown } from "./preview";

const input = document.querySelector<HTMLTextAreaElement>("#input")!;
const output = document.querySelector<HTMLDivElement>("#output")!;

let next: Output | null = null;

/** Paints the latest output at most once a frame. */
function show(out: Output) {
  if (next === null) requestAnimationFrame(paint);
  next = out;
}

function paint() {
  const out = next!;
  next = null;
  output.classList.toggle("stale", out.stale);
  output.classList.toggle("streaming", out.streaming);
  output.classList.toggle("markdown", out.preview);
  if (!out.preview) {
    output.textContent = out.text;
    return;
  }
  renderMarkdown(output, out.text);
  if (!out.streaming) renderDiagrams(output);
}

// Go may receive the calls out of order: it keeps the latest by its number.
let typed = 0;
input.addEventListener("input", () => Editor.input(++typed, input.value));
events.inputReplaced.on((text) => {
  input.value = text;
  input.focus();
});
events.outputChanged.on(show);

const snap = await Editor.attach();
input.value = snap.input;
show(snap.output);
input.focus();
