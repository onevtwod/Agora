export type Locale = 'en' | 'ms' | 'zh';

export const locales: Locale[] = ['en', 'ms', 'zh'];

export const defaultLocale: Locale = 'en';

export const localeNames: Record<Locale, string> = {
  en: 'English',
  ms: 'Bahasa Melayu',
  zh: '中文',
};

export const localeFlags: Record<Locale, string> = {
  en: '🇬🇧',
  ms: '🇲🇾',
  zh: '🇨🇳',
};
