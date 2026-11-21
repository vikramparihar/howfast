/**
 * Digit slider animation (MIT) — adapted from
 * https://github.com/sadhinvr/counterAnimeVanillaJS
 */

type DigitSlide = {
  root: HTMLDivElement;
};

export class CounterAnime {
  private readonly root: HTMLDivElement;
  private readonly slideWrap: HTMLDivElement;
  private slides: DigitSlide[] = [];
  private dots: HTMLSpanElement[] = [];
  private display = "0";

  constructor(parent: HTMLElement, initial = "0") {
    this.root = el("div", "numberAnimation");
    this.slideWrap = el("div", "numberSlideWrapper");
    this.root.appendChild(this.slideWrap);
    parent.appendChild(this.root);
    this.setDisplay(initial);
  }

  destroy() {
    this.root.remove();
  }

  setDisplay(input: string) {
    const next = sanitizeDisplay(input);
    const changed = next !== this.display;
    this.display = next;
    if (changed) this.syncDom();
    this.translate();
  }

  private syncDom() {
    const tokens = tokenize(this.display);
    const digitCount = tokens.filter((t) => t === "digit").length;
    const dotCount = tokens.filter((t) => t === "dot").length;

    while (this.slides.length < digitCount) this.addSlide();
    while (this.slides.length > digitCount) this.slides.pop();

    while (this.dots.length < dotCount) {
      const dot = el("span", "numberDot", ".");
      this.dots.push(dot);
    }
    while (this.dots.length > dotCount) this.dots.pop();

    this.slideWrap.replaceChildren();
    let di = 0;
    let doti = 0;
    for (const t of tokens) {
      if (t === "dot") {
        this.slideWrap.appendChild(this.dots[doti++]);
      } else {
        this.slideWrap.appendChild(this.slides[di++].root);
      }
    }
  }

  private addSlide() {
    const root = el("div", "numberSlide");
    root.style.transform = "translateY(9em)";
    for (let j = 0; j < 10; j++) {
      root.appendChild(el("div", "num", String(j)));
    }
    this.slides.push({ root });
  }

  private translate() {
    let i = 0;
    for (const ch of this.display) {
      if (ch === ".") continue;
      const slide = this.slides[i++];
      if (!slide) break;
      slide.root.style.transform = `translateY(-${ch}em)`;
    }
  }
}

function tokenize(display: string): ("digit" | "dot")[] {
  const out: ("digit" | "dot")[] = [];
  for (const ch of display) {
    if (ch === ".") out.push("dot");
    else if (ch >= "0" && ch <= "9") out.push("digit");
  }
  return out;
}

function sanitizeDisplay(input: string): string {
  let s = input.trim();
  if (!s || s === "—") return "0";
  s = s.replace(/[^0-9.]/g, "");
  const dot = s.indexOf(".");
  if (dot !== -1) s = s.slice(0, dot + 1) + s.slice(dot + 1).replace(/\./g, "");
  return s || "0";
}

function el<K extends keyof HTMLElementTagNameMap>(
  tag: K,
  className: string,
  text?: string,
): HTMLElementTagNameMap[K] {
  const node = document.createElement(tag);
  node.className = className;
  if (text !== undefined) node.textContent = text;
  return node;
}

export function formatSpeedCounter(value: number): string {
  if (value <= 0.05) return "0";
  if (value < 10) return (Math.round(value * 10) / 10).toFixed(1);
  return String(Math.round(value));
}