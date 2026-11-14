import React from 'react';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import { api } from '../../services/api';
import type { ChannelData, InstanceData, OfferingData } from '../../types/api';
import { configuredSiteRoutes } from './siteModels';
export type { SiteRoute } from './siteModels';

export function useSiteModels() {
  const client = useQueryClient();
  const instances = useQuery({ queryKey: ['instances'], queryFn: () => api.listResources<InstanceData>('instances') });
  const instance = instances.data?.items[0];
  const channels = useQuery({ queryKey: ['channels', instance?.id], queryFn: () => api.listAllResources<ChannelData>('channels', { instance_id: instance?.id }), enabled: !!instance });
  const offerings = useQuery({ queryKey: ['offerings', instance?.id], queryFn: () => api.listAllResources<OfferingData>('offerings', { instance_id: instance?.id }), enabled: !!instance });
  const groups = useQuery({ queryKey: ['catalog-groups'], queryFn: () => api.getCatalogGroups(), enabled: !!instance });
  const routes = React.useMemo(() => configuredSiteRoutes(instance?.id ?? '', channels.data?.items ?? [], offerings.data?.items ?? [], groups.data?.items ?? []), [instance?.id, channels.data, offerings.data, groups.data]);
  const [syncing, setSyncing] = React.useState(false);
  const refresh = async () => { await Promise.all(['instances', 'channels', 'offerings', 'catalog-groups', 'changes', 'site-pricing'].map((key) => client.invalidateQueries({ queryKey: [key] }))); };
  const sync = async () => {
    if (!instance) return;
    setSyncing(true);
    try { await api.syncInstance(instance.id); await refresh(); }
    finally { setSyncing(false); }
  };
  return { instance, routes, groups: groups.data?.items ?? [],
    channels: (channels.data?.items ?? []).filter((channel) => channel.data.present_remotely !== false),
    error: instances.error || channels.error || offerings.error || groups.error,
    loading: instances.isPending || (!!instance && (channels.isPending || offerings.isPending || groups.isPending)),
    refreshing: instances.isFetching || channels.isFetching || offerings.isFetching || groups.isFetching,
    sync, syncing, refresh };
}
