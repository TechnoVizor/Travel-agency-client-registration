import { notFound } from "next/navigation";

// Any path that doesn't match a real page under /[locale] lands here and
// throws, so it renders through app/[locale]/layout.tsx (which owns <html>
// and <body>) and app/[locale]/not-found.tsx — instead of falling back to
// the bare root layout, which has neither and errors in Next 16.
export default function CatchAllNotFound() {
  notFound();
}
