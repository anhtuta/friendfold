import { Suspense } from "react";

import { AuthPending } from "@/components/AuthPending";
import { FriendsPage } from "@/components/FriendsPage";
import { columnWidthClass } from "@/lib/styles";

export default function Page() {
  return (
    // FriendsPage reads the tab from the URL, which only the browser knows.
    <Suspense
      fallback={
        <main className={`${columnWidthClass} flex grow flex-col justify-center py-16`}>
          <AuthPending />
        </main>
      }
    >
      <FriendsPage />
    </Suspense>
  );
}
