import { useState } from "react";
import { useTranslation } from "react-i18next";
import {
  BellIcon,
  CheckIcon,
  CopyIcon,
  ExternalLinkIcon,
  HistoryIcon,
  RssIcon,
} from "@/components/icons";
import type { IconComponent } from "@/components/icons";
import { Input } from "@/components/ui/input";
import { Button } from "@/components/ui/button";
import {
  Popover,
  PopoverTrigger,
  PopoverContent,
  PopoverTitle,
  PopoverDescription,
} from "@/components/ui/popover";
import type { FeedLinks } from "@/types/feeds";
import { copyText } from "@/lib/copy-text";

function Feed({
  icon: Icon,
  label,
  href,
  copied,
  onCopy,
}: {
  icon: IconComponent;
  label: string;
  href: string;
  copied: boolean;
  onCopy: (href: string) => void;
}) {
  const { t } = useTranslation("todos");
  const [manual, setManual] = useState("");
  const copy = async () => {
    const url = new URL(href, window.location.href).href;
    try {
      await copyText(url);
      setManual("");
      onCopy(href);
    } catch {
      onCopy("");
      setManual(url);
    }
  };
  return (
    <div>
      <div className="flex items-center justify-between gap-2">
        <a
          href={href}
          target="_blank"
          rel="noreferrer"
          className="flex min-w-0 items-center gap-2 font-semibold text-foreground hover:link-mark"
        >
          <Icon className="size-5 shrink-0" />
          {label}
          <ExternalLinkIcon className="size-3.5 shrink-0" />
        </a>
        <Button
          size="sm"
          variant={copied ? "soft" : "outline"}
          onClick={copy}
          aria-label={t("feed.copyLabel", { label })}
        >
          {copied ? <CheckIcon /> : <CopyIcon />}
          <span aria-live="polite">{copied ? t("feed.copied") : t("feed.copy")}</span>
        </Button>
      </div>
      {manual && (
        <Input
          readOnly
          aria-label={label}
          className="mt-2"
          value={manual}
          onFocus={(e) => e.currentTarget.select()}
        />
      )}
    </div>
  );
}

export function RssFeeds({ feeds }: { feeds: FeedLinks }) {
  const { t } = useTranslation("todos");
  const [copied, setCopied] = useState("");
  return (
    <Popover onOpenChange={() => setCopied("")}>
      <PopoverTrigger render={<Button variant="ghost" size="sm" />}>
        <RssIcon />
        {t("rss")}
      </PopoverTrigger>
      <PopoverContent align="end" className="w-80">
        <PopoverTitle>{t("feed.title")}</PopoverTitle>
        <PopoverDescription>{t("feed.help")}</PopoverDescription>
        <Feed
          icon={BellIcon}
          label={t("attention")}
          href={feeds.todos}
          copied={copied === feeds.todos}
          onCopy={setCopied}
        />
        <Feed
          icon={HistoryIcon}
          label={t("events")}
          href={feeds.events}
          copied={copied === feeds.events}
          onCopy={setCopied}
        />
        <p className="text-xs leading-relaxed text-muted-foreground">{t("feed.private")}</p>
      </PopoverContent>
    </Popover>
  );
}
