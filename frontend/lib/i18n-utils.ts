import { type Locale, locales, defaultLocale } from '@/i18n/config';

/**
 * Validates if a given locale string is a valid supported locale
 */
export function isValidLocale(locale: string | undefined): locale is Locale {
  return locales.includes(locale as Locale);
}

/**
 * Gets a valid locale from a string, falling back to default if invalid
 */
export function getValidLocale(locale: string | undefined): Locale {
  return isValidLocale(locale) ? locale : defaultLocale;
}

/**
 * Creates a localized path by prefixing with the given locale
 */
export function localizedPath(path: string, locale: Locale): string {
  // Remove leading slash if present
  const cleanPath = path.startsWith('/') ? path.slice(1) : path;
  return `/${locale}/${cleanPath}`;
}

/**
 * Extracts the locale from a pathname
 */
export function getLocaleFromPathname(pathname: string): Locale | null {
  const segments = pathname.split('/');
  const potentialLocale = segments[1];
  return isValidLocale(potentialLocale) ? potentialLocale : null;
}

/**
 * Removes the locale prefix from a pathname
 */
export function removeLocalePrefix(pathname: string): string {
  const locale = getLocaleFromPathname(pathname);
  if (locale) {
    return pathname.replace(`/${locale}`, '') || '/';
  }
  return pathname;
}

/**
 * Switches the locale in a given pathname
 */
export function switchLocaleInPathname(pathname: string, newLocale: Locale): string {
  const currentLocale = getLocaleFromPathname(pathname);
  if (currentLocale) {
    return pathname.replace(`/${currentLocale}`, `/${newLocale}`);
  }
  return `/${newLocale}${pathname}`;
}
