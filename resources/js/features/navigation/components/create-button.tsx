import { matchesKeyboardEvent } from "@tanstack/react-hotkeys";
import { useWorkspacePage } from "@/lib/workspace";
import { SectionArt } from "@/components/layout/section-art";
import { Fragment } from "react";
import { Link, router } from "@inertiajs/react";
import { ChevronDownIcon, PlusIcon } from "@/components/icons";
import { useTranslation } from "react-i18next";

import { ButtonLink } from "@/components/common/button-link";
import { Button } from "@/components/ui/button";
import { ButtonGroup } from "@/components/ui/button-group";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import { Kbd } from "@/components/ui/kbd";
import { useCreateTargets } from "@/features/navigation/lib/create-targets";
import { Hotkeys } from "@/features/navigation/lib/hotkeys";
import type { QuickAddTarget } from "@/features/navigation/lib/navigation";

export function CreateButton() {
  const { t } = useTranslation("shell");
  const { main, contextual, items } = useCreateTargets();
  const { component } = useWorkspacePage();
  if (!main || (!contextual && component !== "Dashboard")) return null;
  const collection =
    ["Dashboard", "ContactOverview/Index", "Deals/NextSteps"].includes(component) ||
    /^(Invoices|Estimates|Expenses|Generators|ExpenseGenerators|Inventory|InventoryMoves|Contacts|Deals|InvoiceDrafts|EstimateDrafts|UninvoicedContacts)\/Index$/.test(
      component,
    );
  if (!collection) return null;
  const groups = [1, 2, 3]
    .map((g) => items.filter((item) => item.group === g && item !== main))
    .filter((g) => g.length > 0);
  return (
    <ButtonGroup shape="pill" aria-label={t("quickAdd.label")}>
      <ButtonLink
        variant="create"
        href={main.href}
        aria-label={t(`create.${main.key}` as "create.newInvoice")}
        aria-keyshortcuts={Hotkeys.Create.defaultHotkey}
        data-slot="button"
      >
        <PlusIcon data-icon="inline-start" />
        <span className="hidden items-center gap-2 sm:inline-flex">
          {t(`create.${main.key}` as "create.newInvoice")}
          <Kbd aria-hidden>{Hotkeys.Create.defaultHotkey}</Kbd>
        </span>
      </ButtonLink>
      {groups.length > 0 && (
        <DropdownMenu>
          <DropdownMenuTrigger
            render={<Button variant="split" size="icon" aria-label={t("quickAdd.label")} />}
          >
            <ChevronDownIcon className="transition-transform group-aria-expanded/button:rotate-180" />
          </DropdownMenuTrigger>
          <DropdownMenuContent
            align="end"
            sideOffset={8}
            className="w-80 p-1.5"
            onKeyDown={(e) => {
              const item = items.find(
                ({ menuShortcut }) =>
                  menuShortcut && matchesKeyboardEvent(e.nativeEvent, menuShortcut.defaultHotkey),
              );
              if (!item) return;
              e.preventDefault();
              router.visit(item.href);
            }}
          >
            {groups.map((group, i) => (
              <Fragment key={group[0]!.key}>
                {i > 0 && <DropdownMenuSeparator />}
                <DropdownMenuGroup>
                  {group.map((item) => (
                    <CreateItem key={item.key} item={item} />
                  ))}
                </DropdownMenuGroup>
              </Fragment>
            ))}
          </DropdownMenuContent>
        </DropdownMenu>
      )}
    </ButtonGroup>
  );
}

function CreateItem({ item }: { item: QuickAddTarget }) {
  const { t } = useTranslation("shell");
  return (
    <DropdownMenuItem render={<Link href={item.href} />} className="h-10">
      <SectionArt item={item} />
      <span className="flex-1">
        <span className="sr-only">{t(`items.${item.key}`)} </span>
        <span aria-hidden>{t(`quickAdd.nouns.${item.key}` as "quickAdd.nouns.newInvoice")}</span>
      </span>
      {item.menuShortcut && <Kbd>{item.menuShortcut.defaultHotkey}</Kbd>}
    </DropdownMenuItem>
  );
}
