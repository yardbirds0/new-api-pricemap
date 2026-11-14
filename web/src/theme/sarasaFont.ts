import manifest from '../assets/fonts/sarasa/manifest.json';
import { SHARD_URLS } from '../assets/fonts/sarasa/shardUrls';

const STYLE_ELEMENT_ID = 'pricemap-sarasa-shards';
let registered = false;

/**
 * Registers the remaining Sarasa Mono SC unicode-range shards (`001`..`120` across weights 400/700).
 * Browsers only fetch the `.woff2` shards whose `unicode-range` appears in rendered text, avoiding
 * eager network downloads while preventing fallback to Windows `NSimSun` (`新宋体`) on CJK glyphs
 * outside shard `000`.
 */
export function registerSarasaFontShards(): void {
  if (registered || typeof document === 'undefined') return;
  registered = true;

  if (document.getElementById(STYLE_ELEMENT_ID)) return;

  const rules: string[] = [];
  const localMap = manifest.local as Record<string, readonly string[]>;

  for (const shard of manifest.shards) {
    if (shard.name === '000') continue;
    for (const weight of manifest.weights) {
      const key = `${weight}-${shard.name}`;
      const url = SHARD_URLS[key];
      if (!url) continue;
      const locals = (localMap[String(weight)] ?? [])
        .map((name) => `local("${name}")`)
        .join(', ');
      const src = locals ? `${locals}, url("${url}") format("woff2")` : `url("${url}") format("woff2")`;
      rules.push(
        `@font-face{font-family:"${manifest.family}";src:${src};font-weight:${weight};font-style:normal;font-display:swap;unicode-range:${shard.unicodeRange};}`,
      );
    }
  }

  if (rules.length === 0) return;

  const styleEl = document.createElement('style');
  styleEl.id = STYLE_ELEMENT_ID;
  styleEl.textContent = rules.join('\n');
  document.head.appendChild(styleEl);
}
