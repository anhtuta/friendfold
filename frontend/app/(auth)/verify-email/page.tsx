import { Suspense } from "react";

import { AccountLayout } from "@/components/AccountLayout";
import { VerifyEmailForm } from "@/components/VerifyEmailForm";
import { verifyEmailHeading, verifyEmailWorking } from "@/lib/copy";
import { statusTextClass } from "@/lib/styles";

export default function Page() {
  return (
    <Suspense
      fallback={
        <AccountLayout heading={verifyEmailHeading}>
          <p className={statusTextClass}>{verifyEmailWorking}</p>
        </AccountLayout>
      }
    >
      <VerifyEmailForm />
    </Suspense>
  );
}
