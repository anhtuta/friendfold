import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, describe, expect, it, vi } from "vitest";

import type { AuthState } from "@/components/AuthProvider";
import { composerLabel, postCreatedMessage, postSubmitLabel, viewPostLabel } from "@/lib/copy";
import { minhAuth, signedOutAuth } from "@/lib/testAuth";
import { makePost } from "@/lib/testPosts";

import { AuthContext } from "./AuthProvider";
import { HomeComposer } from "./HomeComposer";

afterEach(() => {
  vi.unstubAllGlobals();
});

function renderHome(auth: AuthState) {
  return render(
    <AuthContext.Provider value={auth}>
      <HomeComposer />
    </AuthContext.Provider>,
  );
}

describe("HomeComposer", () => {
  it("is hidden when signed out", () => {
    renderHome(signedOutAuth);
    expect(screen.queryByLabelText(composerLabel)).not.toBeInTheDocument();
  });

  it("links to the new post after posting", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn<typeof fetch>().mockResolvedValue(
        new Response(JSON.stringify(makePost()), {
          status: 201,
          headers: { "Content-Type": "application/json" },
        }),
      ),
    );
    renderHome(minhAuth);
    await userEvent.type(screen.getByLabelText(composerLabel), "hello");
    await userEvent.click(screen.getByRole("button", { name: postSubmitLabel }));
    expect(await screen.findByText(postCreatedMessage, { exact: false })).toBeInTheDocument();
    expect(screen.getByRole("link", { name: viewPostLabel })).toHaveAttribute(
      "href",
      "/p/193848201234567893",
    );
  });
});
