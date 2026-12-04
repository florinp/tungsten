import { useGlobalSearch, useT } from '@tungsten-admin/core';
import { SearchIcon } from 'lucide-react';
import { lazy, Suspense, useState } from 'react';
import { Button } from '@/components/ui/button';

// cmdk and the dialog load the first time the search opens.
const GlobalSearchView = lazy(() => import('@/components/tungsten/global-search-view'));

/**
 * GlobalSearch is the shell's search button. It opens a dialog that
 * searches the panel's resources, also with the panel's shortcut, such as
 * Cmd+K or Ctrl+K.
 */
export function GlobalSearch() {
  const search = useGlobalSearch();
  const t = useT();
  // The view mounts once opened, then stays to keep the dialog's closing
  // animation.
  const [loaded, setLoaded] = useState(false);
  if (!search) return null;
  if (search.open && !loaded) setLoaded(true);

  return (
    <>
      <Button variant="outline" size="sm" className="text-muted-foreground" onClick={() => search.setOpen(true)} aria-keyshortcuts={search.shortcut || undefined}>
        <SearchIcon />
        <span className="hidden sm:inline">{t('search.open')}</span>
        {search.shortcut && <kbd className="pointer-events-none hidden rounded border bg-muted px-1.5 font-mono text-[10px] font-medium sm:inline">{search.shortcut}</kbd>}
      </Button>
      {loaded && (
        <Suspense fallback={null}>
          <GlobalSearchView search={search} />
        </Suspense>
      )}
    </>
  );
}
