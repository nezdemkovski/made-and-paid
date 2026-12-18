import { Head } from "@inertiajs/react";
import { useTranslation } from "react-i18next";

import { CatSpot } from "@/components/common/cat-spot";
import { Cat } from "@/components/layout/cats";
import { ButtonLink } from "@/components/common/button-link";
import {
  Empty,
  EmptyContent,
  EmptyDescription,
  EmptyHeader,
  EmptyTitle,
} from "@/components/ui/empty";

interface Props {
  error: {
    status: number;
    message: string;
  };
}

export default function Error({ error }: Props) {
  const { t } = useTranslation();
  const notFound = error.status === 404;
  const title = notFound ? t("notFound.title") : t("errors.generic");
  return (
    <>
      <Head title={title} />
      <Empty className="my-auto min-h-96">
        <EmptyHeader>
          <CatSpot src={notFound ? Cat.Searching : Cat.Repair} />
          <EmptyTitle>{title}</EmptyTitle>
          <EmptyDescription>{notFound ? t("notFound.text") : error.message}</EmptyDescription>
        </EmptyHeader>
        <EmptyContent className="flex-row justify-center">
          <ButtonLink variant="secondary" href="/dashboard">
            {t("nav.dashboard")}
          </ButtonLink>
        </EmptyContent>
      </Empty>
    </>
  );
}
