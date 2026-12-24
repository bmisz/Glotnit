import { defineConfig } from 'vitepress'

// https://vitepress.dev/reference/site-config
export default defineConfig({
  title: "Glotnit",
  description: "A multi-language templater to scaffold your project in seconds.",
  themeConfig: {
    // https://vitepress.dev/reference/default-theme-config
    nav: [
      { text: 'Home', link: '/' },
      { text: 'Quick Start', link: '/getting-started' }
    ],

    sidebar: [
      {
        text: 'Usage',
        items: [
          { text: 'Getting Started', link: '/getting-started' },
          { text: 'Settings', link: '/settings' },
          { text: 'Generate', link: '/generate' },
          { text: 'Initializer', link: '/init' },
          { text: 'Runner', link: '/run' }
        ]
      }
    ],

    socialLinks: [
      { icon: 'github', link: 'https://github.com/bmisz/Glotnit' }
    ]
  }
})
