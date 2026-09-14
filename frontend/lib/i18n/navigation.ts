import { createNavigation } from "next-intl/navigation";
import { routing } from "./routing";

// Locale-aware replacements for next/link + next/navigation. Import Link,
// useRouter, usePathname, redirect, getPathname from here across the app.
export const { Link, redirect, usePathname, useRouter, getPathname } =
  createNavigation(routing);
