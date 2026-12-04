import { defineConfig } from 'vitepress';

// The Tungsten documentation site, built with VitePress:
//
//   cd docs/site && npm install && npm run dev   (or npm run build)
export default defineConfig({
  title: 'Tungsten',
  description: 'An admin panel framework for Laravel for Go, with an Inertia, React and shadcn/ui frontend.',
  // Served from GitHub Pages at https://florinp.github.io/tungsten/
  // (.github/workflows/docs.yml).
  base: '/tungsten/',
  cleanUrls: true,
  themeConfig: {
    nav: [
      { text: 'Guide', link: '/installation' },
      { text: 'Commands', link: '/commands' },
    ],
    sidebar: [
      {
        text: 'Getting started',
        items: [
          { text: 'Introduction', link: '/' },
          { text: 'Installation', link: '/installation' },
          { text: 'Upgrading', link: '/upgrading' },
        ],
      },
      {
        text: 'Building a panel',
        items: [
          { text: 'Panels', link: '/panels' },
          { text: 'Resources', link: '/resources' },
          { text: 'Forms', link: '/forms' },
          { text: 'Tables', link: '/tables' },
          { text: 'Actions', link: '/actions' },
          { text: 'Infolists', link: '/infolists' },
          { text: 'Widgets', link: '/widgets' },
          { text: 'Custom pages', link: '/custom-pages' },
          { text: 'Data sources', link: '/data-sources' },
          { text: 'Notifications, exports and imports', link: '/notifications' },
          { text: 'Tenancy', link: '/tenancy' },
        ],
      },
      {
        text: 'Users and appearance',
        items: [
          { text: 'Authentication', link: '/auth' },
          { text: 'Theming', link: '/theming' },
          { text: 'Translations', link: '/i18n' },
        ],
      },
      {
        text: 'Extending',
        items: [
          { text: 'Custom components', link: '/custom-components' },
          { text: 'Plugins', link: '/plugins' },
        ],
      },
      {
        text: 'Reference',
        items: [
          { text: 'Testing', link: '/testing' },
          { text: 'Commands', link: '/commands' },
        ],
      },
    ],
    search: { provider: 'local' },
  },
});
