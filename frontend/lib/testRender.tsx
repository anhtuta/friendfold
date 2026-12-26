import { render } from "@testing-library/react";
import type { ReactElement } from "react";

import { AuthContext, type AuthState } from "@/components/AuthProvider";
import { signedOutAuth } from "@/lib/testAuth";

/** Renders for a signed-out visitor, or for the given auth state. */
export function renderAs(ui: ReactElement, auth: AuthState = signedOutAuth) {
  return render(ui, {
    wrapper: ({ children }) => <AuthContext.Provider value={auth}>{children}</AuthContext.Provider>,
  });
}

/** A JSON API response for a stubbed fetch. */
export function jsonResponse(body: unknown, status = 200): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { "Content-Type": "application/json" },
  });
}
