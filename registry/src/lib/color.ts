type RGB = { r: number; g: number; b: number; a: number };

const clamp = (n: number, max: number) => Math.min(Math.max(Math.round(n), 0), max);
const hex2 = (n: number) => clamp(n, 255).toString(16).padStart(2, '0');

/**
 * parseColor reads a color in any supported format. Colors travel as text
 * in the field's format: "#rrggbb", "rgb(r, g, b)", "rgba(r, g, b, a)" or
 * "hsl(h, s%, l%)". The native color input speaks hex, so values are
 * converted to and from it.
 */
export function parseColor(text: string): RGB | undefined {
  const value = text.trim().toLowerCase();
  let m = /^#?([0-9a-f]{6})$/.exec(value);
  if (m) {
    const n = Number.parseInt(m[1]!, 16);
    return { r: (n >> 16) & 255, g: (n >> 8) & 255, b: n & 255, a: 1 };
  }
  m = /^#?([0-9a-f]{3})$/.exec(value);
  if (m) {
    const [r, g, b] = [...m[1]!].map((c) => Number.parseInt(c + c, 16));
    return { r: r!, g: g!, b: b!, a: 1 };
  }
  m = /^rgba?\(\s*(\d{1,3})\s*,\s*(\d{1,3})\s*,\s*(\d{1,3})\s*(?:,\s*([\d.]+)\s*)?\)$/.exec(value);
  if (m) return { r: Number(m[1]), g: Number(m[2]), b: Number(m[3]), a: m[4] === undefined ? 1 : Number(m[4]) };
  m = /^hsl\(\s*(\d{1,3})\s*,\s*(\d{1,3})%\s*,\s*(\d{1,3})%\s*\)$/.exec(value);
  if (m) return { ...hslToRgb(Number(m[1]), Number(m[2]) / 100, Number(m[3]) / 100), a: 1 };

  return undefined;
}

function hslToRgb(h: number, s: number, l: number) {
  const k = (n: number) => (n + h / 30) % 12;
  const a = s * Math.min(l, 1 - l);
  const f = (n: number) => l - a * Math.max(-1, Math.min(k(n) - 3, Math.min(9 - k(n), 1)));

  return { r: f(0) * 255, g: f(8) * 255, b: f(4) * 255 };
}

function rgbToHsl({ r, g, b }: RGB) {
  const [rr, gg, bb] = [r / 255, g / 255, b / 255];
  const max = Math.max(rr, gg, bb);
  const min = Math.min(rr, gg, bb);
  const l = (max + min) / 2;
  if (max === min) return { h: 0, s: 0, l };
  const d = max - min;
  const s = l > 0.5 ? d / (2 - max - min) : d / (max + min);
  const h = max === rr ? (gg - bb) / d + (gg < bb ? 6 : 0) : max === gg ? (bb - rr) / d + 2 : (rr - gg) / d + 4;

  return { h: h * 60, s, l };
}

/** formatColor writes a color in format: hex, rgb, rgba or hsl. */
export function formatColor(color: RGB, format: string): string {
  switch (format) {
    case 'rgb':
      return `rgb(${clamp(color.r, 255)}, ${clamp(color.g, 255)}, ${clamp(color.b, 255)})`;
    case 'rgba':
      return `rgba(${clamp(color.r, 255)}, ${clamp(color.g, 255)}, ${clamp(color.b, 255)}, ${Math.min(Math.max(color.a, 0), 1)})`;
    case 'hsl': {
      const { h, s, l } = rgbToHsl(color);
      return `hsl(${clamp(h, 360)}, ${clamp(s * 100, 100)}%, ${clamp(l * 100, 100)}%)`;
    }
  }

  return `#${hex2(color.r)}${hex2(color.g)}${hex2(color.b)}`;
}
