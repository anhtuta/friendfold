import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, describe, expect, it, vi } from "vitest";

import type { Comment } from "@/lib/api/client";
import {
  commentAddedStatus,
  commentDeletedLabel,
  commentGoneError,
  commentLabel,
  commentLengthLabel,
  commentOptionsLabel,
  commentsEmpty,
  commentsHeading,
  commentsLoadError,
  commentsMoreError,
  commentSubmitLabel,
  deletePostLabel,
  editCommentLabel,
  editPostLabel,
  genericAuthError,
  keepCommentLabel,
  loadMoreLabel,
  postEditedLabel,
  retryLabel,
  saveEditLabel,
  signInToCommentLabel,
} from "@/lib/copy";
import type { CommentsResult } from "@/lib/loadComments";
import { lanAuth, minhAuth, signedOutAuth } from "@/lib/testAuth";
import { lan, makeComment, makeThread } from "@/lib/testComments";
import { makePost } from "@/lib/testPosts";
import { jsonResponse, renderAs } from "@/lib/testRender";

import type { AuthState } from "./AuthProvider";
import { maxCommentLength } from "./CommentForm";
import { CommentList } from "./CommentList";

function stubFetch(...responses: Response[]) {
  const fetchMock = vi.fn<typeof fetch>();
  for (const res of responses) {
    fetchMock.mockResolvedValueOnce(res);
  }
  vi.stubGlobal("fetch", fetchMock);
  return fetchMock;
}

const apiError = (status: number, code: string, message: string) =>
  jsonResponse({ error: { code, message } }, status);
const noContent = () => new Response(null, { status: 204 });
const page = (items: Comment[], nextCursor: string | null = null): CommentsResult => ({
  kind: "ok",
  page: { items, nextCursor },
});

function renderList(initial: CommentsResult, auth: AuthState = lanAuth) {
  const onCountChange = vi.fn();
  renderAs(<CommentList post={makePost()} initial={initial} onCountChange={onCountChange} />, auth);
  return onCountChange;
}

const shown = () =>
  screen
    .queryAllByRole("article")
    .map((a) => /comment \d+/.exec(a.textContent)?.[0] ?? a.textContent);
const item = (text: string) => screen.getByText(text).closest("article") as HTMLElement;
const box = () => screen.getByRole("textbox", { name: commentLabel });
const button = (name: string) => screen.getByRole("button", { name });

/** Opens a comment's menu and picks an action. */
async function pick(name: string, action: string) {
  await userEvent.click(button(commentOptionsLabel(name)));
  await userEvent.click(button(action));
}

afterEach(() => {
  vi.unstubAllGlobals();
});

describe("CommentList", () => {
  it("puts a new comment at the top and empties the box", async () => {
    const fetchMock = stubFetch(jsonResponse(makeComment({ id: "9", author: lan }), 201));
    const onCountChange = renderList(page([makeComment({ id: "2" }), makeComment({ id: "1" })]));
    expect(button(commentSubmitLabel)).toBeDisabled();
    await userEvent.type(box(), "comment 9");
    await userEvent.tab();
    await userEvent.keyboard("{Enter}");
    await waitFor(() => {
      expect(shown()).toEqual(["comment 9", "comment 2", "comment 1"]);
    });
    expect(box()).toHaveValue("");
    expect(box()).toHaveFocus();
    expect(screen.getByRole("status")).toHaveTextContent(commentAddedStatus);
    expect(onCountChange).toHaveBeenCalledExactlyOnceWith(1);
    const [url, init] = fetchMock.mock.calls[0] ?? [];
    expect(String(url)).toMatch(/\/v1\/posts\/193848201234567893\/comments$/);
    expect(init?.method).toBe("POST");
    expect(init?.body).toBe(JSON.stringify({ body: "comment 9" }));
  });

  it.each([
    [apiError(429, "rate_limited", "Too many attempts"), "Too many attempts"],
    [apiError(404, "not_found", "Resource not found"), commentGoneError],
    [apiError(500, "internal_error", "Internal error"), genericAuthError],
  ])("keeps the text when sending fails (%#)", async (res, message) => {
    stubFetch(res);
    const onCountChange = renderList(page([]));
    await userEvent.type(box(), "hello");
    await userEvent.click(button(commentSubmitLabel));
    expect(await screen.findByRole("alert")).toHaveTextContent(message);
    expect(box()).toHaveValue("hello");
    expect(box()).toHaveFocus();
    expect(onCountChange).not.toHaveBeenCalled();
  });

  it("checks the session again after a 401", async () => {
    stubFetch(apiError(401, "unauthenticated", "Authentication required"));
    const refresh = vi.fn(async () => {});
    renderList(page([]), { ...lanAuth, refresh });
    await userEvent.type(box(), "hello");
    await userEvent.click(button(commentSubmitLabel));
    await waitFor(() => {
      expect(refresh).toHaveBeenCalledOnce();
    });
  });

  it("counts characters like the API and stops at the limit", async () => {
    renderList(page([]));
    const paste = async (text: string) => {
      await userEvent.clear(box());
      await userEvent.click(box());
      await userEvent.paste(text);
    };
    await paste("👋".repeat(maxCommentLength));
    expect(screen.getByText(commentLengthLabel(2000, 2000))).toBeInTheDocument();
    expect(button(commentSubmitLabel)).toBeEnabled();
    await paste("👋".repeat(maxCommentLength + 1));
    expect(button(commentSubmitLabel)).toBeDisabled();
  });

  it("edits a comment and keeps its replies", async () => {
    stubFetch(
      jsonResponse(
        makeComment({ id: "2", author: lan, body: "comment 5", editedAt: "2026-12-26T09:00:00Z", replies: null }),
      ),
    );
    renderList(page([makeThread("2", ["21"], { author: lan })]));
    await pick("Lan", editPostLabel);
    const field = screen.getByRole("textbox", { name: editCommentLabel });
    expect(field).toHaveFocus();
    expect(field).toHaveValue("comment 2");
    await userEvent.clear(field);
    await userEvent.type(field, "comment 5");
    await userEvent.click(button(saveEditLabel));
    await waitFor(() => {
      expect(shown()).toEqual(["comment 5", "comment 21"]);
    });
    expect(item("comment 5")).toHaveTextContent(postEditedLabel);
    expect(item("comment 5")).toHaveFocus();
  });

  it("deletes a comment and moves the focus to the next one", async () => {
    const fetchMock = stubFetch(noContent());
    const onCountChange = renderList(
      page([makeComment({ id: "2", author: lan }), makeComment({ id: "1" })]),
    );
    await pick("Lan", deletePostLabel);
    expect(button(keepCommentLabel)).toHaveFocus();
    await userEvent.click(button(keepCommentLabel));
    expect(item("comment 2")).toHaveFocus();
    await pick("Lan", deletePostLabel);
    await userEvent.click(button(deletePostLabel));
    await waitFor(() => {
      expect(shown()).toEqual(["comment 1"]);
    });
    expect(item("comment 1")).toHaveFocus();
    expect(screen.getByRole("status")).toHaveTextContent(commentDeletedLabel);
    expect(onCountChange).toHaveBeenCalledExactlyOnceWith(-1);
    expect(fetchMock.mock.calls[0]?.[1]?.method).toBe("DELETE");
  });

  it("keeps comments that load while a delete is on its way", async () => {
    let finishDelete: (response: Response) => void = () => {};
    vi.stubGlobal(
      "fetch",
      vi.fn((_url: string, init?: RequestInit) =>
        init?.method === "DELETE"
          ? new Promise<Response>((resolve) => {
              finishDelete = resolve;
            })
          : Promise.resolve(jsonResponse({ items: [makeComment({ id: "1" })], nextCursor: null })),
      ),
    );
    renderList(page([makeComment({ id: "2", author: lan })], "next"));
    await pick("Lan", deletePostLabel);
    await userEvent.click(button(deletePostLabel));
    await userEvent.click(button(loadMoreLabel));
    await waitFor(() => {
      expect(shown()).toEqual(["comment 2", "comment 1"]);
    });
    finishDelete(noContent());
    await waitFor(() => {
      expect(shown()).toEqual(["comment 1"]);
    });
    expect(item("comment 1")).toHaveFocus();
  });

  it("leaves a placeholder above the replies of a deleted comment", async () => {
    stubFetch(noContent());
    renderList(page([makeThread("2", ["21"], { author: lan })]));
    await pick("Lan", deletePostLabel);
    await userEvent.click(button(deletePostLabel));
    await waitFor(() => {
      expect(shown()).toEqual([commentDeletedLabel, "comment 21"]);
    });
    expect(screen.getByRole("article", { name: commentDeletedLabel })).toHaveFocus();
  });

  it("focuses the heading when the last comment is gone, also if it was gone already", async () => {
    stubFetch(apiError(404, "not_found", "Resource not found"));
    renderList(page([makeComment({ author: lan })]));
    await pick("Lan", deletePostLabel);
    await userEvent.click(button(deletePostLabel));
    expect(await screen.findByText(commentsEmpty)).toBeInTheDocument();
    expect(screen.getByRole("heading", { name: commentsHeading })).toHaveFocus();
  });

  it("keeps a comment that could not be deleted", async () => {
    stubFetch(apiError(429, "rate_limited", "Too many attempts"));
    const onCountChange = renderList(page([makeComment({ author: lan })]));
    await pick("Lan", deletePostLabel);
    await userEvent.click(button(deletePostLabel));
    expect(await screen.findByRole("alert")).toHaveTextContent("Too many attempts");
    expect(shown()).toEqual(["comment 1"]);
    expect(onCountChange).not.toHaveBeenCalled();
  });

  it("lets post authors delete, but not edit, other people's comments", async () => {
    renderList(page([makeThread("2", ["21"])]), minhAuth);
    for (const text of ["comment 2", "comment 21"]) {
      await userEvent.click(within(item(text)).getByRole("button", { name: commentOptionsLabel("Hoa") }));
      expect(button(deletePostLabel)).toHaveFocus();
      expect(screen.queryByRole("button", { name: editPostLabel })).not.toBeInTheDocument();
      await userEvent.keyboard("{Escape}");
    }
  });

  it("offers nothing on other people's comments to anyone else", () => {
    renderList(page([makeThread("2", ["21"])]));
    expect(screen.queryByRole("button", { name: commentOptionsLabel("Hoa") })).not.toBeInTheDocument();
  });

  it("shows signed-out visitors the comments and a sign-in link", () => {
    renderList(page([makeComment()]), signedOutAuth);
    expect(shown()).toEqual(["comment 1"]);
    expect(screen.getByRole("link", { name: signInToCommentLabel })).toHaveAttribute("href", "/login");
    expect(screen.queryByRole("textbox")).not.toBeInTheDocument();
  });

  it("loads more without duplicates and keeps the focus on the page", async () => {
    const fetchMock = stubFetch(
      jsonResponse({ items: [], nextCursor: "example-second" }),
      jsonResponse({ items: [makeComment({ id: "2" }), makeComment({ id: "1" })], nextCursor: null }),
    );
    renderList(page([makeComment({ id: "2" })], "example-first"));
    const more = button(loadMoreLabel);
    more.focus();
    await userEvent.keyboard("{Enter}");
    await waitFor(() => {
      expect(more).toHaveAttribute("aria-disabled", "false");
    });
    expect(more).toHaveFocus();
    await userEvent.keyboard("{Enter}");
    await waitFor(() => {
      expect(shown()).toEqual(["comment 2", "comment 1"]);
    });
    expect(more).not.toBeInTheDocument();
    expect(document.body).not.toHaveFocus();
    expect(fetchMock.mock.calls.map(([url]) => String(url).split("cursor=")[1])).toEqual([
      "example-first",
      "example-second",
    ]);
  });

  it("does not call a short page empty while more remain", () => {
    renderList(page([], "example-cursor"));
    expect(screen.queryByText(commentsEmpty)).not.toBeInTheDocument();
    expect(button(loadMoreLabel)).toBeInTheDocument();
  });

  it("keeps the comments when loading more fails, and retries", async () => {
    stubFetch(
      apiError(500, "internal_error", "Internal error"),
      jsonResponse({ items: [makeComment({ id: "1" })], nextCursor: null }),
    );
    renderList(page([makeComment({ id: "2" })], "example-cursor"));
    await userEvent.click(button(loadMoreLabel));
    expect(await screen.findByRole("alert")).toHaveTextContent(commentsMoreError);
    expect(shown()).toEqual(["comment 2"]);
    await userEvent.click(button(retryLabel));
    await waitFor(() => {
      expect(shown()).toEqual(["comment 2", "comment 1"]);
    });
    expect(screen.queryByRole("alert")).not.toBeInTheDocument();
  });

  it("retries the first page, and shows a comment written meanwhile once", async () => {
    const mine = makeComment({ id: "9", author: lan });
    const fetchMock = stubFetch(
      jsonResponse(mine, 201),
      jsonResponse({ items: [mine, makeComment({ id: "1" })], nextCursor: null }),
    );
    renderList({ kind: "error" });
    expect(screen.getByRole("alert")).toHaveTextContent(commentsLoadError);
    expect(screen.queryByText(commentsEmpty)).not.toBeInTheDocument();
    await userEvent.type(box(), "comment 9");
    await userEvent.click(button(commentSubmitLabel));
    await screen.findByText("comment 9");
    await userEvent.click(button(retryLabel));
    await waitFor(() => {
      expect(shown()).toEqual(["comment 9", "comment 1"]);
    });
    expect(String(fetchMock.mock.calls[1]?.[0])).toMatch(/\/comments$/);
  });
});
