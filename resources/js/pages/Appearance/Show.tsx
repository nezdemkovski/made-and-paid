import { CountryFeature } from "@/types/shared";
import { SettingsSection, SettingsForm } from "@/features/settings/components/settings-form";
import { QrCodeIcon, GlobeIcon, FileTextIcon } from "@/components/icons";
import { appearanceHref } from "@/features/appearance/lib/tabs";
import type { Theme, ThemeDesign } from "@/types/documents";
import { router, useForm } from "@inertiajs/react";
import { useState } from "react";
import type { CSSProperties } from "react";
import { CheckIcon, ImagePlusIcon, PenToolIcon, PipetteIcon } from "@/components/icons";
import { useTranslation } from "react-i18next";

import { Segmented } from "@/components/common/segmented";
import { PageHeader } from "@/components/layout/page";
import { Button } from "@/components/ui/button";
import { FieldError } from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { RadioGroup, RadioGroupItem } from "@/components/ui/radio-group";
import { Spinner } from "@/components/ui/spinner";
import { Switch } from "@/components/ui/switch";

import { InvoicePreview } from "@/features/appearance/components/invoice-preview";
import { AppearanceTab } from "@/types/settings";
import { COVER_PATHS } from "@/features/appearance/lib/covers";
import { useAccess, useLocalCurrency, useToday } from "@/features/navigation/lib/shell-props";
import { ThemeSample } from "@/features/appearance/components/theme-sample";
import { useConfirm } from "@/components/common/confirm";
import { cn } from "cn";
import type { Attachment } from "@/types/documents";

interface Appearance {
  theme: Theme;
  theme_color: string;
  show_qr: boolean;
  header_cover: string;
  condensed_lines: boolean;
  supplier_title: string;
  invoice_qr_message: string;
  expense_qr_message: string;
  domestic_totals: boolean;
  webinvoice_history: string;
  pdf_name_with_slug: boolean;
}

interface Props {
  appearance: Appearance;
  tab: AppearanceTab;
  themes: ThemeDesign[];
  headerCovers: string[];
  supplierTitles: string[];
  invoiceQrMessages: string[];
  expenseQrMessages: string[];
  webinvoiceHistories: string[];
  logo: Attachment | null;
  signature: Attachment | null;
  slug: string;
}

const fileUrl = (file: Attachment) => `/files/${file.id}`;

const LineSpacing = {
  Airy: "airy",
  Condensed: "condensed",
} as const;
type LineSpacing = (typeof LineSpacing)[keyof typeof LineSpacing];

const PdfName = {
  Plain: "plain",
  Slug: "slug",
} as const;
type PdfName = (typeof PdfName)[keyof typeof PdfName];

export default function Show(props: Props) {
  const { t } = useTranslation("settings");
  const tab = props.tab;
  const output = useAccess().supports(CountryFeature.PaymentQRCode)
    ? "menu.output.title"
    : "menu.documentsOutput.title";
  return (
    <>
      <PageHeader title={tab === AppearanceTab.Options ? t(output) : t("appearance.title")} />
      {tab === AppearanceTab.Options ? (
        <OptionsEditor key={JSON.stringify(props.appearance)} {...props} />
      ) : (
        <LookEditor key={JSON.stringify(props.appearance)} {...props} />
      )}
    </>
  );
}

function CoverThumb({ cover, color }: { cover: string; color: string }) {
  return (
    <svg viewBox="0 0 600 150" preserveAspectRatio="none" className="h-8 w-full" aria-hidden>
      <rect width="600" height="150" fill={color} />
      {(COVER_PATHS[cover] ?? []).map(([d, o]) => (
        <path key={d} d={d} fill="var(--white)" fillOpacity={o} />
      ))}
    </svg>
  );
}

function ImageUpload({
  id,
  label,
  hint,
  accept,
  endpoint,
  file,
}: {
  id: string;
  label: string;
  hint: string;
  accept: string;
  endpoint: string;
  file: Attachment | null;
}) {
  const { t } = useTranslation("settings");
  const { t: tc } = useTranslation();
  const [confirm, dialog] = useConfirm();
  const upload = useForm<{ file: File | null }>({ file: null });
  const [over, setOver] = useState(false);
  const send = (chosen?: File) => {
    if (!chosen || upload.processing) return;
    upload.transform(() => ({ file: chosen }));
    upload.post(endpoint, { forceFormData: true, preserveScroll: true });
  };
  const Icon = id === "logo" ? ImagePlusIcon : PenToolIcon;
  return (
    <div className="flex min-w-0 flex-col gap-1">
      {dialog}
      <label
        htmlFor={id}
        onDragOver={(e) => {
          e.preventDefault();
          setOver(true);
        }}
        onDragLeave={() => setOver(false)}
        onDrop={(e) => {
          e.preventDefault();
          setOver(false);
          send(e.dataTransfer.files[0]);
        }}
        className={cn(
          "relative flex min-h-26 cursor-pointer flex-col items-center justify-center gap-1.5 rounded-xl border border-dashed border-control p-2 text-center text-sm hover:bg-highlight has-focus-visible:ring-2",
          over ? "bg-highlight" : "bg-surface",
        )}
      >
        <input
          id={id}
          type="file"
          className="sr-only"
          aria-label={label}
          accept={accept}
          disabled={upload.processing}
          aria-invalid={!!upload.errors.file}
          onChange={(e) => {
            send(e.target.files?.[0]);
            e.target.value = "";
          }}
        />
        {upload.processing ? (
          <Spinner />
        ) : file ? (
          <img
            src={fileUrl(file)}
            alt={label}
            className="max-h-12 max-w-full rounded bg-white p-1"
          />
        ) : (
          <Icon className="size-6" />
        )}
        <span className="font-semibold">{label}</span>
        <span className="text-xs text-muted-foreground">{file ? t("proof.replace") : hint}</span>
      </label>
      {upload.errors.file && <FieldError>{upload.errors.file}</FieldError>}
      {file && (
        <Button
          type="button"
          variant="link-muted"
          size="sm"
          onClick={() =>
            confirm({
              title: t("proof.remove", { name: label }),
              destructive: true,
              confirm: tc("actions.remove"),
              onConfirm: () => router.delete(endpoint, { preserveScroll: true }),
            })
          }
        >
          {tc("actions.remove")}
        </Button>
      )}
    </div>
  );
}

function useAppearanceForm(appearance: Appearance) {
  const form = useForm<Appearance>(appearance);
  const save = (tab: AppearanceTab, done: () => void) => {
    form.transform((data) =>
      Object.fromEntries(
        Object.entries(data).filter(
          ([key, value]) => value !== appearance[key as keyof Appearance],
        ),
      ),
    );
    form.put(appearanceHref(tab), { preserveScroll: true, onSuccess: done });
  };
  return { form, save };
}

function LookEditor({ appearance, themes, headerCovers, supplierTitles, logo, signature }: Props) {
  const { t } = useTranslation("settings");
  const { form, save } = useAppearanceForm(appearance);
  const v = form.data;
  const design = themes.find((x) => x.value === v.theme);
  const palette = [...themes.map((x) => x.color), "#107967"];
  const valid = /^#[0-9a-f]{6}$/i.test(v.theme_color);
  const color = valid ? v.theme_color : appearance.theme_color;
  const [custom, setCustom] = useState(false);
  const pick = (tone: string) => {
    setCustom(true);
    form.setData("theme_color", tone);
  };
  const select = (choice: Theme) => {
    const chosen = themes.find((x) => x.value === choice);
    if (!chosen) return;
    const match = !custom && v.theme_color.toLowerCase() === design?.color;
    form.setData({ ...v, theme: choice, theme_color: match ? chosen.color : v.theme_color });
  };
  return (
    <div className="invoice-studio">
      <InvoicePreview
        input={{ ...v, theme_color: color }}
        images={`${logo?.id}-${signature?.id}`}
        theme={design?.name ?? v.theme}
      />
      <div className="min-h-0 min-w-0 overflow-y-auto overscroll-contain bg-card" scroll-region="">
        <SettingsForm
          form={form}
          onReset={() => setCustom(false)}
          className="flex flex-col"
          onSave={(done) => save(AppearanceTab.Look, done)}
        >
          <section className="grid gap-3 p-4 md:px-6 md:py-5">
            <h2 className="font-heading text-xl">{t("proof.layout")}</h2>
            <RadioGroup
              aria-label={t("appearance.theme")}
              value={v.theme}
              onValueChange={(theme) => select(theme as Theme)}
              className="grid grid-cols-3 gap-2 sm:gap-3"
            >
              {themes.map((x) => (
                <label
                  key={x.value}
                  className={cn(
                    "group relative flex min-w-0 cursor-pointer flex-col items-stretch overflow-hidden rounded-xl border text-center transition-colors hover:border-foreground has-focus-visible:ring-2 has-focus-visible:ring-foreground has-focus-visible:ring-offset-2",
                    v.theme === x.value ? "border-ink bg-gold text-ink shadow-lip" : "bg-surface",
                  )}
                >
                  <RadioGroupItem
                    value={x.value}
                    aria-label={t("appearance.chooseTheme", { name: x.name })}
                    overlay
                  />
                  <div className="mx-1.5 mt-2">
                    <ThemeSample html={x.sample} />
                  </div>
                  <span
                    className={cn(
                      "border-t px-1 py-1 text-sm font-bold",
                      v.theme === x.value ? "border-ink" : "bg-card",
                    )}
                  >
                    {x.name}
                  </span>
                  {v.theme === x.value && (
                    <span className="absolute top-1 right-1 grid size-5 place-items-center rounded-full border border-ink bg-gold text-ink">
                      <CheckIcon className="size-3.5" strokeWidth={3} />
                    </span>
                  )}
                </label>
              ))}
            </RadioGroup>
          </section>
          <section className="grid gap-4 p-4 md:px-6 md:py-5">
            <div className="grid gap-2">
              <label htmlFor="theme-color" className="font-bold">
                {t("appearance.color")}
              </label>
              <div className="flex flex-wrap items-center gap-3">
                <div className="flex flex-wrap items-center gap-1.5">
                  {palette.map((tone) => (
                    <button
                      type="button"
                      key={tone}
                      aria-label={tone}
                      aria-pressed={tone.toLowerCase() === v.theme_color.toLowerCase()}
                      onClick={() => pick(tone)}
                      className="size-7 cursor-pointer rounded-full border border-ink/25 bg-(--tone) transition-transform hover:scale-110 focus-visible:ring-2 focus-visible:ring-foreground aria-pressed:ring-2 aria-pressed:ring-foreground aria-pressed:ring-offset-2 aria-pressed:ring-offset-card"
                      style={{ "--tone": tone } as CSSProperties}
                    />
                  ))}
                </div>
                <div className="flex min-w-0 items-center gap-1.5">
                  <label className="relative grid size-10 cursor-pointer place-items-center overflow-hidden rounded-lg border border-control bg-field hover:bg-highlight has-focus-visible:ring-2">
                    <PipetteIcon className="size-4.5" />
                    <input
                      type="color"
                      aria-label={t("appearance.customColor")}
                      className="absolute inset-0 size-full cursor-pointer opacity-0"
                      value={color}
                      onChange={(e) => pick(e.target.value)}
                    />
                  </label>
                  <Input
                    id="theme-color"
                    required
                    pattern="#[a-fA-F0-9]{6}"
                    title={t("proof.hex")}
                    aria-invalid={!!form.errors.theme_color}
                    className="w-27"
                    maxLength={7}
                    value={v.theme_color}
                    onChange={(e) => pick(e.target.value)}
                  />
                </div>
              </div>
              {form.errors.theme_color && <FieldError>{form.errors.theme_color}</FieldError>}
            </div>
            {design?.cover && (
              <div className="grid gap-2">
                <span className="font-bold">{t("appearance.cover")}</span>
                <RadioGroup
                  aria-label={t("appearance.cover")}
                  value={v.header_cover}
                  onValueChange={(c) => form.setData("header_cover", c as string)}
                  className="grid grid-cols-4 gap-2"
                >
                  {headerCovers.map((c, i) => (
                    <label
                      key={c}
                      className={cn(
                        "relative cursor-pointer overflow-hidden rounded-lg border border-control has-focus-visible:ring-2",
                        c === v.header_cover &&
                          "ring-2 ring-foreground ring-offset-2 ring-offset-card",
                      )}
                    >
                      <RadioGroupItem
                        value={c}
                        aria-label={t("appearance.coverN", { n: i + 1 })}
                        overlay
                      />
                      <CoverThumb cover={c} color={color} />
                    </label>
                  ))}
                </RadioGroup>
              </div>
            )}
            <div className="flex flex-col gap-1.5">
              <span className="font-bold">{t("appearance.spacing")}</span>
              <Segmented
                aria-label={t("appearance.spacing")}
                value={v.condensed_lines ? LineSpacing.Condensed : LineSpacing.Airy}
                onChange={(x) => form.setData("condensed_lines", x === LineSpacing.Condensed)}
                options={[
                  { value: LineSpacing.Airy, label: t("appearance.airy") },
                  { value: LineSpacing.Condensed, label: t("appearance.condensed") },
                ]}
                className="w-full *:flex-1"
              />
            </div>

            {design?.footerSupplier && (
              <div className="flex flex-col gap-1.5">
                <span className="font-bold">{t("appearance.supplierTitle")}</span>
                <Segmented
                  aria-label={t("appearance.supplierTitle")}
                  value={v.supplier_title}
                  onChange={(supplier_title) => form.setData("supplier_title", supplier_title)}
                  options={supplierTitles.map((x) => ({
                    value: x,
                    label: t(`appearance.titles.${x}` as "appearance.titles.thanks"),
                  }))}
                  className="w-full *:flex-1"
                />
              </div>
            )}
          </section>
        </SettingsForm>
        <section className="grid gap-3 p-4 md:px-6 md:py-5">
          <h2 className="text-xl">{t("proof.brand")}</h2>
          <div className="grid grid-cols-2 gap-3">
            <ImageUpload
              id="logo"
              label={t("appearance.logo")}
              hint={t("appearance.logoHint")}
              accept="image/png,image/jpeg,image/gif,image/svg+xml"
              endpoint="/settings/appearance/logo"
              file={logo}
            />
            <ImageUpload
              id="signature"
              label={t("appearance.signature")}
              hint={t("appearance.signatureHint")}
              accept="image/png,image/jpeg,image/gif"
              endpoint="/settings/appearance/signature"
              file={signature}
            />
          </div>
          <p className="text-sm text-muted-foreground">{t("proof.upload")}</p>
        </section>
      </div>
    </div>
  );
}

function Radios({
  name,
  label,
  value,
  onChange,
  options,
}: {
  name: string;
  label: string;
  value: string;
  onChange: (value: string) => void;
  options: { value: string; label: string }[];
}) {
  return (
    <RadioGroup
      aria-label={label}
      value={value}
      onValueChange={(v) => onChange(v as string)}
      className="flex flex-col gap-2"
    >
      {options.map((o) => (
        <div key={o.value} className="flex items-center gap-2">
          <RadioGroupItem value={o.value} id={`${name}-${o.value}`} />
          <Label htmlFor={`${name}-${o.value}`}>{o.label}</Label>
        </div>
      ))}
    </RadioGroup>
  );
}

function OptionsEditor({
  appearance,
  invoiceQrMessages,
  expenseQrMessages,
  webinvoiceHistories,
  slug,
}: Props) {
  const { t } = useTranslation("settings");
  const { form, save } = useAppearanceForm(appearance);
  const v = form.data;
  const qr = useAccess().supports(CountryFeature.PaymentQRCode);
  const localCurrency = useLocalCurrency();
  const example = `${useToday().slice(0, 4)}-0001.pdf`;

  return (
    <SettingsForm form={form} onSave={(done) => save(AppearanceTab.Options, done)}>
      <SettingsSection icon={qr ? QrCodeIcon : FileTextIcon} title={t("appearance.onInvoice")}>
        <div className="flex items-center gap-3">
          <Switch
            id="qr"
            checked={v.show_qr}
            onCheckedChange={(show_qr) => form.setData("show_qr", show_qr)}
          />
          <Label htmlFor="qr">{t("appearance.qrCode")}</Label>
        </div>
        <p className="-mt-3 text-sm text-muted-foreground">
          {t(qr ? "appearance.qrHint" : "appearance.qrEuroHint")}
        </p>
        {qr && (
          <>
            <h3 className="pt-4 font-bold">{t("appearance.qrMessage")}</h3>
            <div className="grid gap-6 sm:grid-cols-2">
              <div className="flex flex-col gap-2">
                <span className="text-sm font-bold">{t("appearance.forInvoices")}</span>
                {v.show_qr ? (
                  <>
                    <Radios
                      name="invoice-qr"
                      label={t("appearance.qrInvoices")}
                      value={v.invoice_qr_message}
                      onChange={(x) => form.setData("invoice_qr_message", x)}
                      options={invoiceQrMessages.map((x) => ({
                        value: x,
                        label: t(`appearance.invoiceQr.${x}` as "appearance.invoiceQr.qrplatba"),
                      }))}
                    />
                    <p className="text-xs text-muted-foreground">{t("appearance.qrTruncate")}</p>
                  </>
                ) : (
                  <p className="text-sm text-muted-foreground">{t("appearance.qrOff")}</p>
                )}
              </div>
              <div className="flex flex-col gap-2">
                <span className="text-sm font-bold">{t("appearance.forExpenses")}</span>
                <Radios
                  name="expense-qr"
                  label={t("appearance.qrExpenses")}
                  value={v.expense_qr_message}
                  onChange={(x) => form.setData("expense_qr_message", x)}
                  options={expenseQrMessages.map((x) => ({
                    value: x,
                    label: t(`appearance.expenseQr.${x}` as "appearance.expenseQr.qrplatba"),
                  }))}
                />
                <p className="text-xs text-muted-foreground">{t("appearance.qrExpensesHint")}</p>
              </div>
            </div>
          </>
        )}
        <div className="flex items-center gap-3 pt-4">
          <Switch
            id="domestic"
            checked={v.domestic_totals}
            onCheckedChange={(domestic_totals) => form.setData("domestic_totals", domestic_totals)}
          />
          <Label htmlFor="domestic">{t("appearance.domesticTotals", { localCurrency })}</Label>
        </div>
        <p className="-mt-3 text-sm text-muted-foreground">
          {t("appearance.domesticHint", { localCurrency })}
        </p>
      </SettingsSection>

      <SettingsSection icon={GlobeIcon} title={t("appearance.onWebinvoice")}>
        <span className="text-sm">{t("appearance.history")}</span>
        <Radios
          name="history"
          label={t("appearance.history")}
          value={v.webinvoice_history}
          onChange={(x) => form.setData("webinvoice_history", x)}
          options={webinvoiceHistories.map((x) => ({
            value: x,
            label: t(`appearance.historyMode.${x}` as "appearance.historyMode.none"),
          }))}
        />
        <p className="text-sm text-muted-foreground" aria-live="polite">
          {t(`appearance.historyText.${v.webinvoice_history}` as "appearance.historyText.none")}{" "}
          {t("appearance.historyHint")}
        </p>
      </SettingsSection>

      <SettingsSection icon={FileTextIcon} title={t("appearance.pdfName")}>
        <Radios
          name="pdf-name"
          label={t("appearance.pdfName")}
          value={v.pdf_name_with_slug ? PdfName.Slug : PdfName.Plain}
          onChange={(x) => form.setData("pdf_name_with_slug", x === PdfName.Slug)}
          options={[
            { value: PdfName.Plain, label: example },
            { value: PdfName.Slug, label: `${slug}-${example}` },
          ]}
        />
      </SettingsSection>
    </SettingsForm>
  );
}
