import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, describe, expect, it, vi } from "vitest";

import {
  composerLabel,
  loadMoreLabel,
  postSubmitLabel,
  postsLoadError,
  profilePostsEmpty,
  retryLabel,
} from "@/lib/copy";
import { lanAuth, minhAuth, signedOutAuth } from "@/lib/testAuth";
import { makePost } from "@/lib/testPosts";

import { AuthContext } from "./AuthProvider";

import { ProfilePosts } from "./ProfilePosts";

afterEach(() => {
  vi.unstubAllGlobals();
});

function jsonResponse(body: unknown, status = 200): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { "Content-Type": "application/json" },
  });
}

function stubFetch(...responses: Response[]) {
  const fetchMock = vi.fn<typeof fetch>();
  for (const res of responses) {
    fetchMock.mockResolvedValueOnce(res);
  }
  vi.stubGlobal("fetch", fetchMock);
  return fetchMock;
}

function renderPosts() {
  return render(
    <AuthContext.Provider value={signedOutAuth}>
      <ProfilePosts username="minh" />
    </AuthContext.Provider>,
  );
}

describe("ProfilePosts", () => {
  it("shows the empty state", async () => {
    stubFetch(jsonResponse({ items: [], nextCursor: null }));
    renderPosts();
    expect(await screen.findByText(profilePostsEmpty)).toBeInTheDocument();
  });

  it("loads more posts with the cursor", async () => {
    const fetchMock = stubFetch(
      jsonResponse({ items: [makePost({ id: "2", body: "second" })], nextCursor: "example-cursor" }),
      jsonResponse({ items: [makePost({ id: "1", body: "first" })], nextCursor: null }),
    );
    renderPosts();
    expect(await screen.findByText("second")).toBeInTheDocument();
    expect(String(fetchMock.mock.calls[0]?.[0])).toMatch(/\/v1\/users\/minh\/posts$/);

    await userEvent.click(screen.getByRole("button", { name: loadMoreLabel }));
    expect(await screen.findByText("first")).toBeInTheDocument();
    expect(String(fetchMock.mock.calls[1]?.[0])).toMatch(/cursor=example-cursor/);
    expect(screen.queryByRole("button", { name: loadMoreLabel })).not.toBeInTheDocument();
    const order = screen.getAllByRole("article").map((a) => a.textContent);
    expect(order[0]).toContain("second");
    expect(order[1]).toContain("first");
  });

  it("shows an error with a retry", async () => {
    stubFetch(
      jsonResponse({ error: { code: "internal", message: "boom" } }, 500),
      jsonResponse({ items: [makePost()], nextCursor: null }),
    );
    renderPosts();
    expect(await screen.findByText(postsLoadError)).toBeInTheDocument();
    await userEvent.click(screen.getByRole("button", { name: retryLabel }));
    await waitFor(() => {
      expect(screen.getByText("Coffee with Lan this morning.")).toBeInTheDocument();
    });
  });
});

describe("ProfilePosts on your own profile", () => {
  it("adds a new post to the top", async () => {
    stubFetch(
      jsonResponse({ items: [makePost({ id: "1", body: "older" })], nextCursor: null }),
      jsonResponse(makePost({ id: "2", body: "newer" }), 201),
    );
    render(
      <AuthContext.Provider value={minhAuth}>
        <ProfilePosts username="minh" />
      </AuthContext.Provider>,
    );
    expect(await screen.findByText("older")).toBeInTheDocument();
    await userEvent.type(screen.getByLabelText(composerLabel), "newer");
    await userEvent.click(screen.getByRole("button", { name: postSubmitLabel }));
    expect(await screen.findByText("newer")).toBeInTheDocument();
    const order = screen.getAllByRole("article").map((a) => a.textContent);
    expect(order[0]).toContain("newer");
  });

  it("has no composer on someone else's profile", async () => {
    stubFetch(jsonResponse({ items: [], nextCursor: null }));
    render(
      <AuthContext.Provider value={lanAuth}>
        <ProfilePosts username="minh" />
      </AuthContext.Provider>,
    );
    expect(await screen.findByText(profilePostsEmpty)).toBeInTheDocument();
    expect(screen.queryByLabelText(composerLabel)).not.toBeInTheDocument();
  });
});
