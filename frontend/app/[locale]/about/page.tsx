import type { Metadata } from "next";
import { MapPin, Users, BadgeCheck } from "lucide-react";
import { getTranslations } from "next-intl/server";
import { CountUp } from "@/components/ui/count-up";
import { VideoBanner } from "@/components/ui/video-banner";
import { pageMeta } from "@/lib/seo";

export async function generateMetadata(): Promise<Metadata> {
  const t = await getTranslations("seo");
  const m = t.raw("about") as { title: string; description: string };
  return pageMeta({ ...m, path: "/about" });
}

const ICONS = [MapPin, Users, BadgeCheck];

export default async function AboutPage() {
  const t = await getTranslations("about");
  const intro = t.raw("intro") as string[];
  const stats = t.raw("stats") as { value: string; label: string }[];
  const values = t.raw("values") as { title: string; text: string }[];

  return (
    <div className="px-5 py-12 md:px-10 lg:px-20">
      <VideoBanner
        className="mb-10"
        videoSrc="https://cdn.pixabay.com/video/2023/06/28/169249-840702546_tiny.mp4"
        mobileVideoSrc="/about/about-hero-mobile.mp4"
        posterSrc="/about/about-hero-poster.jpg"
      >
        <div className="absolute inset-0 flex flex-col justify-center gap-4 bg-gradient-to-r from-black/45 to-transparent px-8 md:px-12">
          <h1 className="max-w-xl text-3xl font-bold leading-tight tracking-tight text-white md:text-[44px]">
            {t("title")}
          </h1>
          {intro.map((para, i) => (
            <p key={i} className="max-w-md text-white/90">
              {para}
            </p>
          ))}
        </div>
      </VideoBanner>

      <div className="mt-12 grid gap-8 border-t border-hairline pt-12 sm:grid-cols-3">
        {stats.map((stat) => (
          <div key={stat.label}>
            <div className="text-4xl font-bold text-ink">
              <CountUp value={stat.value} />
            </div>
            <div className="text-sm text-ink-muted">{stat.label}</div>
          </div>
        ))}
      </div>

      <div className="mt-12 grid gap-8 sm:grid-cols-3">
        {values.map((value, i) => {
          const Icon = ICONS[i];
          return (
            <div key={value.title}>
              <Icon className="size-7 text-rausch" strokeWidth={1.7} />
              <h3 className="mt-4 mb-1 text-lg font-semibold text-ink">
                {value.title}
              </h3>
              <p className="text-sm text-ink-muted">{value.text}</p>
            </div>
          );
        })}
      </div>
    </div>
  );
}
