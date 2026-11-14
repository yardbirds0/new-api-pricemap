export interface MappingReferenceSelection {
  /** 'official' for 官方价格表, or a concrete source_id for channel pricing */
  sourceKey: string;
  modelResourceId: string;
  officialId: string;
  updatedAt: string;
}

const STORAGE_KEY = 'pricemap.mapping_reference_prefs.v1';

export function loadMappingReferencePrefs(): Record<string, MappingReferenceSelection> {
  if (typeof window === 'undefined') return {};
  try {
    const raw = window.localStorage.getItem(STORAGE_KEY);
    if (!raw) return {};
    const parsed = JSON.parse(raw);
    if (!parsed || typeof parsed !== 'object' || Array.isArray(parsed)) return {};
    return parsed as Record<string, MappingReferenceSelection>;
  } catch {
    return {};
  }
}

export function saveMappingReferencePref(
  outboundModel: string,
  pref: Omit<MappingReferenceSelection, 'updatedAt'>,
): void {
  const key = outboundModel.trim().toLowerCase();
  if (!key || typeof window === 'undefined') return;
  try {
    const all = loadMappingReferencePrefs();
    all[key] = {
      ...pref,
      updatedAt: new Date().toISOString(),
    };
    window.localStorage.setItem(STORAGE_KEY, JSON.stringify(all));
  } catch {
    // Ignore storage quota errors
  }
}
