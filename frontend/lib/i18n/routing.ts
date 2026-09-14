import { defineRouting } from "next-intl/routing";

// English is served at the bare path; other locales get a prefix once
// their translations exist in the DB (add the code to `locales`).
export const routing = defineRouting({
  locales: ["en", "ru", "lv"],
  defaultLocale: "en",
  localePrefix: "as-needed",
});
