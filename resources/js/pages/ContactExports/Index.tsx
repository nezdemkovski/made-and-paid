import { Link } from "@inertiajs/react";
import { DownloadIcon } from "@/components/icons";
import { useTranslation } from "react-i18next";

import { ButtonAnchor } from "@/components/common/button-link";
import { inner, PageHeader, Panel } from "@/components/layout/page";
import { cn } from "cn";

const ContactExportFormat = {
  Csv: "csv",
  Xml: "xml",
  Vcf: "vcf",
} as const;
type ContactExportFormat = (typeof ContactExportFormat)[keyof typeof ContactExportFormat];

interface Props {
  formats: ContactExportFormat[];
}

const labels: Record<ContactExportFormat, string> = { csv: "CSV", xml: "XML", vcf: "vCard" };

export default function Index({ formats }: Props) {
  const { t } = useTranslation("subjects");
  return (
    <Panel>
      <PageHeader
        title={t("export.title")}
        actions={<Link href="/exports">{t("export.allExports")}</Link>}
      />
      <div className={cn(inner, "flex flex-col items-center gap-4 py-10")}>
        <p>{t("export.saveAs")}</p>
        <div className="flex flex-wrap justify-center gap-3">
          {formats.map((format) => (
            <ButtonAnchor
              key={format}
              variant="outline"
              href={`/contact-exports/${format}`}
              download
            >
              <DownloadIcon data-icon="inline-start" className="text-primary" />
              {labels[format]}
            </ButtonAnchor>
          ))}
        </div>
      </div>
    </Panel>
  );
}
