import type { CatalogGroup, ChannelData, OfferingData, Resource } from '../../types/api';

export interface SiteRoute {
  offering: Resource<OfferingData>;
  channel: Resource<ChannelData>;
  group?: CatalogGroup;
  /** Current outbound model name exposed on this channel (`downstream_model`). */
  name: string;
  /** Actual upstream model identifier sent to the provider (`upstream_model`). */
  upstream: string;
  /** True when `channel.data.model_mapping` explicitly configures this outbound model (or `name !== upstream`). */
  hasExplicitMapping: boolean;
  /** The existing site mapping name if configured on this channel; `undefined` when unmapped pass-through. */
  existingMapping?: string;
}

export function parseChannelMappingMap(raw: unknown): Record<string, string> {
  if (!raw) return {};
  if (typeof raw === 'object' && !Array.isArray(raw)) {
    const out: Record<string, string> = {};
    for (const [k, v] of Object.entries(raw as Record<string, unknown>)) {
      const key = k.trim();
      const val = String(v ?? '').trim();
      if (key && val) out[key] = val;
    }
    return out;
  }
  if (typeof raw === 'string') {
    const trimmed = raw.trim();
    if (!trimmed) return {};
    try {
      const parsed = JSON.parse(trimmed) as unknown;
      if (parsed && typeof parsed === 'object' && !Array.isArray(parsed)) {
        const out: Record<string, string> = {};
        for (const [k, v] of Object.entries(parsed as Record<string, unknown>)) {
          const key = k.trim();
          const val = String(v ?? '').trim();
          if (key && val) out[key] = val;
        }
        return out;
      }
    } catch {
      return {};
    }
  }
  return {};
}

// Discovery does not configure a model. Keep each real site/channel route,
// including disabled channels so that their mappings can still be managed.
export function configuredSiteRoutes(
  instanceId: string,
  channels: Resource<ChannelData>[],
  offerings: Resource<OfferingData>[],
  groups: CatalogGroup[],
): SiteRoute[] {
  const channelEntries = channels.filter(
    (c) => c.data.instance_id === instanceId && c.data.present_remotely !== false,
  );
  const channelMap = new Map(channelEntries.map((c) => [String(c.data.id), c]));
  const channelMappingCache = new Map<string, Record<string, string>>(
    channelEntries.map((c) => [String(c.data.id), parseChannelMappingMap(c.data.model_mapping)]),
  );

  const groupMap = new Map<string, CatalogGroup>();
  for (const group of groups) {
    for (const offering of group.offerings) {
      groupMap.set(offering.id, group);
    }
  }

  return offerings
    .flatMap((offering) => {
      const data = offering.data;
      const channelIdStr = String(data.channel_id);
      const channel = channelMap.get(channelIdStr);
      const name = data.downstream_model;
      if (
        data.instance_id !== instanceId ||
        !channel ||
        !name ||
        data.remote_missing ||
        data.enabled_in_channel !== true
      ) {
        return [];
      }
      const listedModels = (channel.data.models ?? '')
        .split(',')
        .map((value) => value.trim())
        .filter(Boolean);
      if (!listedModels.includes(name)) return [];

      const mappingObj = channelMappingCache.get(channelIdStr) ?? {};
      const inMappingJson = Object.prototype.hasOwnProperty.call(mappingObj, name);
      const hasExplicitMapping = inMappingJson || name !== data.upstream_model;

      return [
        {
          offering,
          channel,
          name,
          upstream: data.upstream_model,
          hasExplicitMapping,
          existingMapping: hasExplicitMapping ? name : undefined,
          group: groupMap.get(offering.id),
        },
      ];
    })
    .sort((a, b) => a.name.localeCompare(b.name) || Number(a.channel.data.id) - Number(b.channel.data.id));
}
