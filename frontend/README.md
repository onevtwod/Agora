# Shop.ai - Smart eCommerce Platform

A modern, multilingual eCommerce platform built with Next.js 16, featuring AI-powered recommendations and comprehensive internationalization support.

## Features

- **Multi-language Support**: English, Bahasa Melayu, and Chinese (中文)
- **Google OAuth**: One-click sign-in with Google accounts
- **Theme System**: Light, dark, and system theme modes
- **Modern UI**: Built with Tailwind CSS 4 and dark mode support
- **Type-Safe**: Full TypeScript implementation
- **Authentication**: Built-in authentication context and API integration
- **Internationalization**: Powered by next-intl with automatic locale detection
- **Server & Client Components**: Optimized performance with Next.js App Router

## Tech Stack

- **Framework**: Next.js 16.0.3 (App Router)
- **Language**: TypeScript 5
- **Styling**: Tailwind CSS 4
- **Internationalization**: next-intl
- **Fonts**: Geist Sans & Geist Mono
- **State Management**: React Context API

## Getting Started

### Prerequisites

- Node.js 20 or higher
- npm, yarn, pnpm, or bun

### Installation

1. Clone the repository:
```bash
git clone <repository-url>
cd shopai
```

2. Install dependencies:
```bash
npm install
```

3. Run the development server:
```bash
npm run dev
```

4. Open your browser and navigate to:
```
http://localhost:3000
```

You'll be automatically redirected to `http://localhost:3000/en` (English version).

### Available Languages

- English: `http://localhost:3000/en`
- Bahasa Melayu: `http://localhost:3000/ms`
- 中文: `http://localhost:3000/zh`

## Project Structure

```
shopai/
├── app/
│   ├── [locale]/              # Locale-based routing
│   │   ├── layout.tsx         # Root layout with i18n
│   │   └── page.tsx           # Home page
│   └── globals.css            # Global styles
├── components/
│   ├── LanguageSwitcher.tsx   # Language switcher component
│   ├── LoginForm.tsx          # Login form with translations
│   └── CustomButton.tsx       # Custom button component
├── contexts/
│   ├── AuthContext.tsx        # Authentication context
│   └── ThemeContext.tsx       # Theme context
├── hooks/
│   ├── useAuth.ts             # Authentication hook
│   └── useTheme.ts            # Theme hook
├── i18n/
│   ├── config.ts              # i18n configuration
│   └── request.ts             # Server-side i18n
├── lib/
│   └── api.ts                 # API client
├── public/
│   └── locales/
│       ├── en/translation.json
│       ├── ms/translation.json
│       └── zh/translation.json
├── middleware.ts              # Locale detection
└── next.config.ts             # Next.js configuration
```

## Internationalization

This project uses `next-intl` for comprehensive internationalization support. See [I18N_GUIDE.md](./I18N_GUIDE.md) for detailed documentation.

### Quick Usage

```tsx
'use client';
import { useTranslations } from 'next-intl';

export default function MyComponent() {
  const t = useTranslations('namespace');
  return <h1>{t('key')}</h1>;
}
```

### Adding Translations

Add translations to `public/locales/{locale}/translation.json`:

```json
{
  "namespace": {
    "key": "Your translation"
  }
}
```

## Theme System

This project features a comprehensive theme system with light mode, dark mode, and system preference support. See [THEME_GUIDE.md](./THEME_GUIDE.md) for detailed documentation.

### Quick Usage

```tsx
'use client';
import useTheme from '@/hooks/useTheme';

export default function MyComponent() {
  const { theme, setTheme } = useTheme();
  return (
    <button onClick={() => setTheme('dark')}>
      Go Dark
    </button>
  );
}
```

### Theme Switcher

```tsx
import { ThemeSwitcherCompact } from '@/components/ThemeSwitcher';

<ThemeSwitcherCompact />
```

### Styling with Themes

```tsx
<div className="bg-white dark:bg-gray-900">
  <h1 className="text-gray-900 dark:text-white">
    Theme-aware content
  </h1>
</div>
```

## Google OAuth

This project supports Google Sign-In for easy authentication. See [GOOGLE_OAUTH_QUICK_SETUP.md](./GOOGLE_OAUTH_QUICK_SETUP.md) for quick setup or [GOOGLE_OAUTH_GUIDE.md](./GOOGLE_OAUTH_GUIDE.md) for detailed documentation.

### Quick Setup

1. Get Google Client ID from [Google Cloud Console](https://console.cloud.google.com/apis/credentials)
2. Add to `.env.local`:
   ```env
   NEXT_PUBLIC_GOOGLE_CLIENT_ID=your-client-id.apps.googleusercontent.com
   ```
3. Restart server: `npm run dev`

The Google Sign-In button will automatically appear on the login form.

## Learn More

To learn more about Next.js, take a look at the following resources:

- [Next.js Documentation](https://nextjs.org/docs) - learn about Next.js features and API.
- [Learn Next.js](https://nextjs.org/learn) - an interactive Next.js tutorial.

You can check out [the Next.js GitHub repository](https://github.com/vercel/next.js) - your feedback and contributions are welcome!

## Deploy on Vercel

The easiest way to deploy your Next.js app is to use the [Vercel Platform](https://vercel.com/new?utm_medium=default-template&filter=next.js&utm_source=create-next-app&utm_campaign=create-next-app-readme) from the creators of Next.js.

Check out our [Next.js deployment documentation](https://nextjs.org/docs/app/building-your-application/deploying) for more details.
