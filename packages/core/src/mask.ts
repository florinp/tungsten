type Token = { slot: RegExp } | { literal: string };

const slots: Record<string, RegExp> = {
  '0': /\d/,
  a: /\p{L}/u,
  '*': /[\p{L}\d]/u,
};

function tokens(pattern: string): Token[] {
  const out: Token[] = [];
  for (let i = 0; i < pattern.length; i++) {
    const c = pattern[i]!;
    if (c === '\\' && i + 1 < pattern.length) {
      out.push({ literal: pattern[++i]! });
    } else if (c in slots) {
      out.push({ slot: slots[c]! });
    } else {
      out.push({ literal: c });
    }
  }

  return out;
}

/**
 * applyMask formats input with a TextInput mask (form.TextInput(...).Mask):
 * "0" is a digit, "a" a letter, "*" a letter or digit, "\\" makes the next
 * character literal, and every other character is a literal. Characters a
 * slot does not accept are dropped, literals are added as the input reaches
 * them, and input past the pattern is cut.
 */
export function applyMask(pattern: string, input: string): string {
  const chars = [...input];
  let i = 0;
  let out = '';
  let pending = '';

  for (const token of tokens(pattern)) {
    if (i >= chars.length) break;
    if ('literal' in token) {
      pending += token.literal;
      if (chars[i] === token.literal) i++;
      continue;
    }
    while (i < chars.length && !token.slot.test(chars[i]!)) i++;
    if (i >= chars.length) break;
    out += pending + chars[i++];
    pending = '';
  }

  return out;
}
