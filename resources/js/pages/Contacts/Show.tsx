import { ListKind } from "@/types/lists";
import { useState } from "react";
import { router } from "@inertiajs/react";
import {
  ChevronDownIcon,
  CirclePlusIcon,
  ContactIcon,
  GlobeIcon,
  MailIcon,
  MergeIcon,
  PencilIcon,
  PhoneIcon,
  Trash2Icon,
} from "@/components/icons";
import { useTranslation } from "react-i18next";

import { ButtonAnchor, ButtonLink } from "@/components/common/button-link";
import { useConfirm } from "@/components/common/confirm";
import { EventList } from "@/components/common/event-list";
import { PrivateNote } from "@/components/common/private-note";
import { Panel, inner, SectionTitle } from "@/components/layout/page";
import { Button } from "@/components/ui/button";
import {
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
} from "@/components/ui/dropdown-menu";
import { Separator } from "@/components/ui/separator";
import {
  ActionMenu,
  ActionTileLink,
  ActionTiles,
} from "@/features/documents/components/action-tiles";
import { DocumentHeader } from "@/features/documents/components/document-header";
import { EstimateRow } from "@/features/estimates/components/estimate-row";
import {
  SubjectDealTable,
  SubjectGeneratorList,
  SubjectStats,
  SubjectTodos,
} from "@/features/subjects/components/subject-detail";
import {
  SubjectExpenseSectionList,
  SubjectInvoiceSectionList,
  SubjectMoreLink,
} from "@/features/subjects/components/subject-sections";
import { SubjectMergeDialog } from "@/features/subjects/components/subject-merge";
import { useContactValues } from "@/features/subjects/lib/contact-values";
import { countryName, mapUrl, zipCode } from "@/lib/format";
import { flag, registrationNumberLabel, vatIdLabel } from "@/lib/labels";
import { useReload } from "@/lib/lookups";
import { cn } from "cn";
import type { ContactDetailProps } from "@/types/contact-details";
import type { Contact } from "@/types/contacts";
import { ContactType } from "@/types/contacts";

const loadEventPage = (page: number) =>
  router.reload({
    only: ["eventPage"],
    data: { events_page: page },
    replace: true,
  });

function Labeled({ label, children }: { label: string; children: React.ReactNode }) {
  return (
    <div>
      <span className="mr-2 text-muted-foreground">{label}</span>
      {children}
    </div>
  );
}

function Card({ s }: { s: Contact }) {
  const { t } = useTranslation("subjects");
  const hasAddress = !!(s.street || s.city || s.zip);
  return (
    <section aria-labelledby="section-subject-card" className="border-t">
      <h2 id="section-subject-card" className="sr-only">
        {t("detail.addressAndMore")}
      </h2>
      <div className={cn(inner, "grid gap-4 py-6 md:grid-cols-3")}>
        <div>
          {s.street && <div>{s.street}</div>}
          {(s.zip || s.city) && (
            <div>{[zipCode(s.zip, s.country), s.city].filter(Boolean).join(" ")}</div>
          )}
          <div>
            {countryName(s.country)}{" "}
            {hasAddress && (
              <small>
                <a href={mapUrl(s)} target="_blank" rel="noopener">
                  {t("detail.map")}
                </a>
              </small>
            )}
          </div>
        </div>
        <div>
          {s.registration_no && (
            <Labeled label={registrationNumberLabel(s.country)}>{s.registration_no}</Labeled>
          )}
          {s.vat_no && <Labeled label={vatIdLabel(s.country)}>{s.vat_no}</Labeled>}
          {s.local_tax_id && (
            <Labeled label={t("fields.localTaxId", { context: s.country })}>
              {s.local_tax_id}
            </Labeled>
          )}
          {(s.bank_account || s.iban) && (
            <Labeled label={t("detail.bankAccount")}>{s.bank_account ?? s.iban}</Labeled>
          )}
        </div>
        <div className="flex flex-col gap-0.5">
          {s.full_name && <div>{s.full_name}</div>}
          {s.phone && (
            <div className="flex items-center gap-2">
              <PhoneIcon className="size-4 text-muted-foreground" />
              <a href={`tel:${s.phone.replace(/\s/g, "")}`}>{s.phone}</a>
            </div>
          )}
          {s.email && (
            <div className="flex items-center gap-2">
              <MailIcon className="size-4 text-muted-foreground" />
              <a href={`mailto:${s.email}`}>{s.email}</a>
            </div>
          )}
          {s.web && (
            <div className="flex items-center gap-2">
              <GlobeIcon className="size-4 text-muted-foreground" />
              <a href={s.web} title={t("detail.webTitle")} target="_blank" rel="noopener">
                {s.web}
              </a>
            </div>
          )}
        </div>
      </div>
      <div className={cn(inner, "flex flex-wrap justify-center gap-3 pb-6")}>
        <ButtonAnchor variant="outline" size="sm" href={`/contacts/${s.id}/vcard`} download>
          <ContactIcon data-icon="inline-start" className="text-primary" />
          {t("detail.vcard")}
        </ButtonAnchor>
        <ButtonLink
          variant="outline"
          size="sm"
          href={`/exports/create?kind=invoices&contact_id=${s.id}`}
        >
          {t("detail.exportInvoices")}
        </ButtonLink>
      </div>
    </section>
  );
}

interface Props extends ContactDetailProps {
  contact: Contact;
}

export default function Show({
  contact: s,
  overview,
  deals,
  events,
  moreEvents,
  eventPage,
  merge,
  openTodos,
  invoiceSections,
  estimateSection,
  generators,
  expenseSections,
  invoices,
  estimates,
  expenses,
}: Props) {
  const { t } = useTranslation("subjects");
  const { t: tc } = useTranslation();
  const [open, setOpen] = useState(false);
  const [merging, setMerging] = useState(false);
  const { reload } = useReload();
  const [confirm, dialog] = useConfirm();
  const supplier = s.type === ContactType.Supplier;
  const loaded = deals !== undefined;
  const shownEstimates = estimates ?? estimateSection;
  const hasDocuments =
    !!invoiceSections?.length ||
    !!expenseSections?.length ||
    !!estimateSection?.items.length ||
    !!deals?.length;

  const values = useContactValues(s);
  const saveNote = (private_note: string | null) =>
    new Promise<void>((resolve) =>
      router.put(
        `/contacts/${s.id}`,
        { ...values, private_note },
        { preserveScroll: true, onFinish: () => resolve() },
      ),
    );

  return (
    <Panel>
      {dialog}
      <SubjectMergeDialog contactId={s.id} merge={merge} open={merging} onOpenChange={setMerging} />
      <DocumentHeader
        title={s.name}
        actions={
          <ActionTiles>
            {!supplier && (
              <ActionTileLink
                primary
                icon={<CirclePlusIcon />}
                label={t("detail.newInvoice")}
                href={`/invoices/create?contact_id=${s.id}`}
              />
            )}
            {!supplier && (
              <ActionTileLink
                icon={<CirclePlusIcon />}
                label={t("detail.newEstimate")}
                href={`/estimates/create?contact_id=${s.id}`}
              />
            )}
            {supplier && (
              <ActionTileLink
                primary
                icon={<CirclePlusIcon />}
                label={t("detail.newExpense")}
                href={`/expenses/create?contact_id=${s.id}`}
              />
            )}
            <ActionTileLink
              icon={<PencilIcon />}
              label={t("edit")}
              href={`/contacts/${s.id}/edit`}
            />
            <ActionMenu label={tc("actions.more")}>
              <DropdownMenuContent align="end">
                <DropdownMenuGroup>
                  <DropdownMenuItem
                    onClick={() => {
                      setMerging(true);
                      reload("merge");
                    }}
                  >
                    <MergeIcon />
                    {t("detail.merge")}
                  </DropdownMenuItem>
                  <DropdownMenuItem
                    variant="destructive"
                    onClick={() =>
                      confirm({
                        title: t("detail.deleteTitle"),
                        description: t("detail.deleteDescription"),
                        confirm: tc("actions.delete"),
                        destructive: true,
                        onConfirm: () => router.delete(`/contacts/${s.id}`),
                      })
                    }
                  >
                    <Trash2Icon />
                    {t("detail.delete")}
                  </DropdownMenuItem>
                </DropdownMenuGroup>
              </DropdownMenuContent>
            </ActionMenu>
          </ActionTiles>
        }
      >
        <div className="mt-1 flex items-center gap-2 text-sm uppercase">
          <span role="img" aria-label={s.country} className="text-lg normal-case">
            {flag(s.country)}
          </span>
          {t(`type.${s.type}`)}
        </div>
      </DocumentHeader>

      <div className={cn(inner, "flex justify-center border-t py-3 md:bg-surface")}>
        <Button variant="outline" size="sm" aria-expanded={open} onClick={() => setOpen((o) => !o)}>
          {t("detail.addressAndMore")}
          <ChevronDownIcon data-icon="inline-end" className={cn(open && "rotate-180")} />
        </Button>
      </div>
      {open && <Card s={s} />}

      {!loaded && overview === undefined ? (
        <div className="h-72 border-t" />
      ) : (
        overview && <SubjectStats s={overview} />
      )}

      <Separator />
      <PrivateNote key={s.id} value={s.private_note} onSave={saveNote} />

      {generators && (
        <>
          <SubjectGeneratorList
            id="section-recurring-generators"
            title={t("detail.recurring")}
            generators={generators.recurring}
            recurring
          />
          <SubjectGeneratorList
            id="section-generators"
            title={t("detail.templates")}
            generators={generators.templates}
            recurring={false}
          />
        </>
      )}

      {expenseSections?.map((section) =>
        expenses?.scope === section.scope ? (
          <SubjectExpenseSectionList key={section.scope} section={expenses} full />
        ) : (
          <SubjectExpenseSectionList key={section.scope} section={section} />
        ),
      )}

      {invoiceSections?.map((section) =>
        invoices?.scope === section.scope ? (
          <SubjectInvoiceSectionList key={section.scope} section={invoices} full />
        ) : (
          <SubjectInvoiceSectionList key={section.scope} section={section} />
        ),
      )}

      {!!deals?.length && (
        <section aria-labelledby="subject-deals">
          <SectionTitle className="border-b bg-surface">
            <span id="subject-deals">{t("detail.deals")}</span>
          </SectionTitle>
          <SubjectDealTable deals={deals} />
        </section>
      )}

      {!!shownEstimates?.items.length && (
        <section aria-labelledby="subject-estimates">
          <SectionTitle className="border-b bg-surface">
            <span id="subject-estimates">{t("detail.estimates")}</span>
          </SectionTitle>
          {shownEstimates.items.map((e) => (
            <EstimateRow key={e.id} e={e} />
          ))}
          {shownEstimates.count > shownEstimates.items.length && (
            <div className={cn(inner, "py-3 text-center")}>
              <SubjectMoreLink data={{ estimates: "1" }} prop={ListKind.Estimates}>
                {t("detail.moreEstimates")}
              </SubjectMoreLink>
            </div>
          )}
        </section>
      )}

      {loaded && !hasDocuments && (
        <p className={cn(inner, "border-t py-8 text-center text-lg")}>
          {supplier ? t("detail.emptySupplier") : t("detail.emptyCustomer")}
        </p>
      )}

      {openTodos && <SubjectTodos todos={openTodos} />}

      {(eventPage || !!events?.length) && (
        <section aria-labelledby="subject-events">
          <SectionTitle className="border-b bg-surface">
            <span id="subject-events">{t("detail.events")}</span>
          </SectionTitle>
          <div className={inner}>
            {eventPage ? (
              eventPage.data.length > 0 ? (
                <EventList events={eventPage.data} />
              ) : (
                <p className="py-6 text-muted-foreground">{t("detail.noEvents")}</p>
              )
            ) : (
              events && <EventList events={events} />
            )}
          </div>
          {eventPage
            ? eventPage.last_page > 1 && (
                <div
                  className={cn(
                    inner,
                    "flex items-center justify-between py-4 text-sm text-muted-foreground",
                  )}
                >
                  <Button
                    variant="outline"
                    size="sm"
                    disabled={eventPage.current_page <= 1}
                    onClick={() => loadEventPage(eventPage.current_page - 1)}
                  >
                    {tc("actions.newer")}
                  </Button>
                  <span>
                    {tc("pagination", {
                      page: eventPage.current_page,
                      pages: eventPage.last_page,
                    })}
                  </span>
                  <Button
                    variant="outline"
                    size="sm"
                    disabled={eventPage.current_page >= eventPage.last_page}
                    onClick={() => loadEventPage(eventPage.current_page + 1)}
                  >
                    {tc("actions.older")}
                  </Button>
                </div>
              )
            : moreEvents && (
                <div className={cn(inner, "py-3 text-center")}>
                  <SubjectMoreLink prop="eventPage" data={{ events_page: "1" }}>
                    {t("detail.moreEvents")}
                  </SubjectMoreLink>
                </div>
              )}
        </section>
      )}
    </Panel>
  );
}
