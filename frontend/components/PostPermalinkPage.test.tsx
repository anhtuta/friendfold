import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, describe, expect, it, vi } from "vitest";

vi.mock("next/navigation", () => ({
  useRouter: () => ({ refresh: vi.fn(), replace: vi.fn(), push: vi.fn() }),
}));

import {
  commentLabel,
  commentLinkName,
  commentOptionsLabel,
  commentSubmitLabel,
  deletePostLabel,
  postNotFoundBody,
  postNotFoundHeading,
} from "@/lib/copy";
import type { CommentsResult } from "@/lib/loadComments";
import { lanAuth, signedOutAuth } from "@/lib/testAuth";
import { lan, makeComment } from "@/lib/testComments";
import { makePost } from "@/lib/testPosts";
import { jsonResponse, renderAs } from "@/lib/testRender";

import { AuthContext } from "./AuthProvider";

import { PostPermalinkPage } from "./PostPermalinkPage";

const noComments = { kind: "ok", page: { items: [], nextCursor: null } } satisfies CommentsResult;

afterEach(() => {
  vi.unstubAllGlobals();
});

describe("PostPermalinkPage", () => {
  it("raises and lowers the post's comment count", async () => {
    const comment = makeComment({ id: "9", author: lan });
    vi.stubGlobal(
      "fetch",
      vi
        .fn<typeof fetch>()
        .mockResolvedValueOnce(jsonResponse(comment, 201))
        .mockResolvedValueOnce(new Response(null, { status: 204 })),
    );
    // One comment is hidden from this viewer, so the count starts at 1.
    renderAs(
      <PostPermalinkPage post={makePost({ commentCount: 1 })} comments={noComments} />,
      lanAuth,
    );
    expect(screen.getByRole("link", { name: commentLinkName(1) })).toHaveAttribute(
      "href",
      "/p/193848201234567893#comments",
    );
    await userEvent.type(screen.getByRole("textbox", { name: commentLabel }), "hi");
    await userEvent.click(screen.getByRole("button", { name: commentSubmitLabel }));
    expect(await screen.findByRole("link", { name: commentLinkName(2) })).toBeInTheDocument();
    await userEvent.click(screen.getByRole("button", { name: commentOptionsLabel("Lan") }));
    await userEvent.click(screen.getByRole("button", { name: deletePostLabel }));
    await userEvent.click(screen.getByRole("button", { name: deletePostLabel }));
    expect(await screen.findByRole("link", { name: commentLinkName(1) })).toBeInTheDocument();
  });

  it("shows the post", () => {
    render(
      <AuthContext.Provider value={signedOutAuth}>
        <PostPermalinkPage post={makePost()} comments={noComments} />
      </AuthContext.Provider>,
    );
    expect(screen.getByRole("heading", { level: 1, name: "Post by Minh" })).toBeInTheDocument();
    expect(screen.getByText("Coffee with Lan this morning.")).toBeInTheDocument();
  });

  it("shows one not-found page for missing and hidden posts", () => {
    render(<PostPermalinkPage post={null} comments={{ kind: "error" }} />);
    expect(screen.getByRole("heading", { level: 1, name: postNotFoundHeading })).toBeInTheDocument();
    expect(screen.getByText(postNotFoundBody)).toBeInTheDocument();
  });
});
