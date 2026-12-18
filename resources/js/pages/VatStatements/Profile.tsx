import { useTranslation } from "react-i18next";

import { PageHeader } from "@/components/layout/page";
import { FilingProfileForm } from "@/features/countries/cz/vat/components/filing-profile-form";
import { LiveSettingsEditor } from "@/features/settings/components/settings-form";
import type { TaxpayerType, VatFilingProfile } from "@/types/vat";

interface Props {
  profile: VatFilingProfile;
  taxpayerTypes: TaxpayerType[];
}

export default function Profile({ profile, taxpayerTypes }: Props) {
  const { t } = useTranslation("vat");
  return (
    <LiveSettingsEditor value={profile}>
      <PageHeader title={t("profile.title")} />
      <FilingProfileForm profile={profile} taxpayerTypes={taxpayerTypes} />
    </LiveSettingsEditor>
  );
}
