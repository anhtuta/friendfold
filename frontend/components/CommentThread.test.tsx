import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, describe, expect, it, vi } from "vitest";

import type { Comment } from "@/lib/api/client";
import {
  cancelEditLabel,
  commentGoneError,
  repliesMoreError,
  replyAddedStatus,
  replyLabel,
  replyToLabel,
  retryLabel,
  viewMoreRepliesLabel,
} from "@/lib/copy";
import { lanAuth, signedOutAuth } from "@/lib/testAuth";
import { lan, makeReply, makeThread } from "@/lib/testComments";
import { makePost } from "@/lib/testPosts";
import { jsonResponse, renderAs } from "@/lib/testRender";

import type { AuthState } from "./AuthProvider";
import { CommentList } from "./CommentList";

// Replies are kept by CommentList, so the thread is tested inside it.
function renderThreads(items: Comment[], auth: AuthState = lanAuth) {
  const onCountChange = vi.fn();
  renderAs(
    <CommentList
      post={makePost()}
      initial={{ kind: "ok", page: { items, nextCursor: null } }}
      onCountChange={onCountChange}
    />,
    auth,
  );
  return onCountChange;
}

function stubFetch(...responses: Response[]) {
  const fetchMock = vi.fn<typeof fetch>();
  for (const res of responses) {
    fetchMock.mockResolvedValueOnce(res);
  }
  vi.stubGlobal("fetch", fetchMock);
  return fetchMock;
}

const shown = () =>
  screen.queryAllByRole("article").map((a) => /comment \d+/.exec(a.textContent)?.[0]);
const item = (text: string) => screen.getByText(text).closest("article") as HTMLElement;
const button = (name: string) => screen.getByRole("button", { name });
const replyBox = () => screen.getByRole("textbox", { name: replyToLabel("Hoa") });
const page = (ids: string[], nextCursor: string | null) =>
  jsonResponse({ items: ids.map((id) => makeReply(id, "2")), nextCursor });

afterEach(() => {
  vi.unstubAllGlobals();
});

describe("CommentThread", () => {
  it("adds a reply at the end of its thread, by keyboard", async () => {
    const fetchMock = stubFetch(jsonResponse(makeReply("23", "2", { author: lan }), 201));
    const onCountChange = renderThreads([makeThread("2", ["21"]), makeThread("1", [], { author: lan })]);
    button(replyToLabel("Hoa")).focus();
    await userEvent.keyboard("{Enter}");
    expect(replyBox()).toHaveFocus();
    await userEvent.type(replyBox(), "comment 23");
    await userEvent.click(button(replyLabel));
    await waitFor(() => {
      expect(shown()).toEqual(["comment 2", "comment 21", "comment 23", "comment 1"]);
    });
    expect(item("comment 23")).toHaveFocus();
    expect(screen.queryByRole("textbox", { name: replyToLabel("Hoa") })).not.toBeInTheDocument();
    expect(screen.getByRole("status")).toHaveTextContent(replyAddedStatus);
    expect(onCountChange).toHaveBeenCalledExactlyOnceWith(1);
    expect(fetchMock.mock.calls[0]?.[1]?.body).toBe(
      JSON.stringify({ body: "comment 23", parentId: "2" }),
    );
  });

  it("keeps the text when the comment is gone, and closes on cancel", async () => {
    stubFetch(jsonResponse({ error: { code: "not_found", message: "Resource not found" } }, 404));
    renderThreads([makeThread("2", [])]);
    await userEvent.click(button(replyToLabel("Hoa")));
    await userEvent.type(replyBox(), "hello");
    await userEvent.click(button(replyLabel));
    expect(await screen.findByRole("alert")).toHaveTextContent(commentGoneError);
    expect(replyBox()).toHaveValue("hello");
    await userEvent.click(button(cancelEditLabel));
    expect(screen.queryByRole("alert")).not.toBeInTheDocument();
    expect(item("comment 2")).toHaveFocus();
  });

  it("offers no reply to a reply, or to a deleted comment", () => {
    renderThreads([
      makeThread("3", ["31"], { deleted: true, author: null, body: null }),
      makeThread("2", ["21"]),
    ]);
    expect(screen.getAllByRole("button", { name: replyToLabel("Hoa") })).toHaveLength(1);
    expect(within(item("comment 2")).getByRole("button", { name: replyToLabel("Hoa") })).toBeVisible();
  });

  it("lets signed-out visitors read more, but not reply", async () => {
    stubFetch(page(["22"], null));
    renderThreads([makeThread("2", ["21"], {}, "example-cursor")], signedOutAuth);
    expect(screen.queryByRole("button", { name: replyToLabel("Hoa") })).not.toBeInTheDocument();
    await userEvent.click(button(viewMoreRepliesLabel));
    expect(await screen.findByText("comment 22")).toBeInTheDocument();
  });

  it("loads more replies without duplicates, and keeps a new one last", async () => {
    const mine = makeReply("99", "2", { author: lan });
    const fetchMock = stubFetch(
      jsonResponse(mine, 201),
      page(["22", "23"], "example-second"),
      jsonResponse({ items: [makeReply("24", "2"), mine], nextCursor: null }),
    );
    renderThreads([makeThread("2", ["21"], {}, "example-first")]);
    await userEvent.click(button(replyToLabel("Hoa")));
    await userEvent.type(replyBox(), "comment 99");
    await userEvent.click(button(replyLabel));
    await screen.findByText("comment 99");

    const more = button(viewMoreRepliesLabel);
    more.focus();
    await userEvent.keyboard("{Enter}");
    await waitFor(() => {
      expect(shown()).toEqual(["comment 2", "comment 21", "comment 22", "comment 23", "comment 99"]);
    });
    expect(more).toHaveFocus();
    await userEvent.keyboard("{Enter}");
    await waitFor(() => {
      expect(shown().slice(-2)).toEqual(["comment 24", "comment 99"]);
    });
    expect(shown()).toHaveLength(6);
    // The button is gone, so the first new reply has the focus.
    expect(more).not.toBeInTheDocument();
    expect(item("comment 24")).toHaveFocus();
    expect(fetchMock.mock.calls.slice(1).map(([url]) => String(url).split("/v1/")[1])).toEqual([
      "comments/2/replies?cursor=example-first",
      "comments/2/replies?cursor=example-second",
    ]);
  });

  it("retries when more replies fail to load", async () => {
    stubFetch(
      jsonResponse({ error: { code: "internal_error", message: "Internal error" } }, 500),
      page([], null),
    );
    renderThreads([makeThread("2", ["21"], {}, "example-cursor")]);
    await userEvent.click(button(viewMoreRepliesLabel));
    expect(await screen.findByRole("alert")).toHaveTextContent(repliesMoreError);
    await userEvent.click(button(retryLabel));
    // The rest is hidden from this viewer: nothing new, and nothing more to load.
    await waitFor(() => {
      expect(screen.queryByRole("button", { name: retryLabel })).not.toBeInTheDocument();
    });
    expect(screen.queryByRole("alert")).not.toBeInTheDocument();
    expect(item("comment 2")).toHaveFocus();
  });
});
