import { Suspense } from "react";

import { AccountLayout } from "@/components/AccountLayout";
import { ResetPasswordForm } from "@/components/ResetPasswordForm";
import { resetPasswordHeading } from "@/lib/copy";

export default function Page() {
  return (
    <Suspense fallback={<AccountLayout heading={resetPasswordHeading} />}>
      <ResetPasswordForm />
    </Suspense>
  );
}
