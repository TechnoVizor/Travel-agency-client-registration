import type { Metadata } from "next";
import { getTranslations } from "next-intl/server";
import { ContactForm } from "@/components/forms/contact-form";
import { TextReveal } from "@/components/ui/text-reveal";
import { pageMeta } from "@/lib/seo";

export async function generateMetadata(): Promise<Metadata> {
  const t = await getTranslations("seo");
  const m = t.raw("contact") as { title: string; description: string };
  return pageMeta({ ...m, path: "/contact" });
}

const CONTACT_PHOTO = "/contact-photo.jpg";
const WINDOW_INSET = { top: "12%", right: "54%", bottom: "34%", left: "12%" };
const CLIP = `inset(${WINDOW_INSET.top} ${WINDOW_INSET.right} ${WINDOW_INSET.bottom} ${WINDOW_INSET.left})`;

export default async function ContactPage() {
  const t = await getTranslations("contact");
  const details = t.raw("details") as { label: string; value: string }[];

  return (
    <div
      className="grid md:grid-cols-2"
      style={{ minHeight: "clamp(620px, 84vh, 840px)" }}
    >
      <div className="relative hidden overflow-hidden bg-surface-inverse md:block">
        {/* eslint-disable-next-line @next/next/no-img-element */}
        <img
          src={CONTACT_PHOTO}
          alt=""
          aria-hidden
          fetchPriority="high"
          decoding="async"
          className="absolute inset-0 size-full object-cover"
          style={{ filter: "blur(16px) brightness(0.5) contrast(1.03)" }}
        />
        {/* eslint-disable-next-line @next/next/no-img-element */}
        <img
          src={CONTACT_PHOTO}
          alt={t("photoAlt")}
          decoding="async"
          className="absolute inset-0 size-full object-cover"
          style={{ clipPath: CLIP }}
        />
        <div
          aria-hidden
          className="absolute border border-white/25"
          style={WINDOW_INSET}
        />
        <div
          aria-hidden
          className="absolute inset-0 mix-blend-soft-light"
          style={{
            opacity: 0.5,
            backgroundImage:
              "url(\"data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='160' height='160'%3E%3Cfilter id='n'%3E%3CfeTurbulence type='fractalNoise' baseFrequency='0.85' numOctaves='2' stitchTiles='stitch'/%3E%3C/filter%3E%3Crect width='100%25' height='100%25' filter='url(%23n)'/%3E%3C/svg%3E\")",
          }}
        />
        <div
          aria-hidden
          className="absolute inset-x-0 bottom-0 h-3/4"
          style={{
            backgroundImage:
              "linear-gradient(to top, rgba(0,0,0,0.78), transparent)",
          }}
        />
        <div className="absolute inset-x-0 bottom-0 p-12 lg:p-16">
          <p className="mb-3 font-mono text-xs uppercase tracking-wider text-white/45">
            {t("panelKicker")}
          </p>
          <p className="tracking-display max-w-[320px] text-3xl font-bold leading-[1.1] text-white lg:text-4xl">
            {t("panelTitle")}
          </p>
          <div className="mt-8 grid grid-cols-2 gap-x-6 gap-y-4">
            {details.map((detail) => (
              <div key={detail.label}>
                <div className="font-mono text-[11px] uppercase tracking-wider text-white/40">
                  {detail.label}
                </div>
                <div className="mt-0.5 text-sm text-white/85">{detail.value}</div>
              </div>
            ))}
          </div>
        </div>
      </div>

      <div className="flex flex-col justify-center px-5 py-16 md:px-10">
        <div className="mx-auto w-full max-w-[480px]">
          <p className="mb-3 font-mono text-xs uppercase tracking-wider text-ink-muted">
            {t("kicker")}
          </p>
          <h1 className="tracking-display text-4xl font-bold text-balance text-ink md:text-5xl">
            <TextReveal text={t("title")} />
          </h1>
          <hr className="my-8 border-hairline" />
          <ContactForm />
        </div>
      </div>
    </div>
  );
}
