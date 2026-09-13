import { SITE_NAME, SITE_URL } from "@/lib/seo";

type Json = Record<string, unknown>;

// JSON.stringify doesn't escape "<", ">", "&", or the JS line/paragraph
// separators, so a Viator-sourced string containing "</script>" could close
// the tag early and inject markup. The unicode escapes below are equivalent
// inside a JSON string and safe wherever this gets embedded. The line and
// paragraph separator characters are built via fromCharCode rather than
// typed literally, since JS treats them as real line terminators and won't
// parse them inside a source file otherwise.
const LINE_SEPARATOR = String.fromCharCode(8232);
const PARAGRAPH_SEPARATOR = String.fromCharCode(8233);

function jsonLdEscape(data: Json | Json[]): string {
  return JSON.stringify(data)
    .replaceAll("&", "\\u0026")
    .replaceAll("<", "\\u003c")
    .replaceAll(">", "\\u003e")
    .replaceAll(LINE_SEPARATOR, "\\u2028")
    .replaceAll(PARAGRAPH_SEPARATOR, "\\u2029");
}

/** Renders one or more schema.org nodes as a JSON-LD script tag. */
export function JsonLd({ data }: { data: Json | Json[] }) {
  return (
    <script
      type="application/ld+json"
      dangerouslySetInnerHTML={{ __html: jsonLdEscape(data) }}
    />
  );
}

/** Organization + WebSite, rendered once sitewide in the locale layout. */
export function OrganizationJsonLd() {
  return (
    <JsonLd
      data={[
        {
          "@context": "https://schema.org",
          "@type": "Organization",
          "@id": `${SITE_URL}/#organization`,
          name: SITE_NAME,
          url: SITE_URL,
          description:
            "Small-group trips and tailor-made itineraries, planned by travelers who've been there.",
        },
        {
          "@context": "https://schema.org",
          "@type": "WebSite",
          "@id": `${SITE_URL}/#website`,
          name: SITE_NAME,
          url: SITE_URL,
          publisher: { "@id": `${SITE_URL}/#organization` },
          potentialAction: {
            "@type": "SearchAction",
            target: {
              "@type": "EntryPoint",
              urlTemplate: `${SITE_URL}/destinations?where={search_term_string}`,
            },
            "query-input": "required name=search_term_string",
          },
        },
      ]}
    />
  );
}
