import type { ComponentEntry } from '@tungsten-admin/core';
import { AnnouncementsBanner } from '@/components/announcements/banner';

/**
 * components are the announcements plugin's React components, by the keys
 * its Go code uses. Spread them into defineAdmin's components in
 * resources/js/tungsten.tsx.
 */
export const components: Record<string, ComponentEntry> = {
  'announcements.banner': { kind: 'layout', component: AnnouncementsBanner },
};
