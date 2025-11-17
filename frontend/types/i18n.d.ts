/**
 * Type definitions for internationalization
 * This provides type safety and autocomplete for translation keys
 */

type Messages = typeof import('../public/locales/en/translation.json');

declare global {
  // Use type safe message keys with `next-intl`
  interface IntlMessages extends Messages {}
}

export {};
