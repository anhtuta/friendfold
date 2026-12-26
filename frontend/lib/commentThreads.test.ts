import { describe, expect, it } from "vitest";

import type { Comment } from "@/lib/api/client";
import {
  appendComments,
  focusAfterRemoval,
  mergeReplies,
  removeComment,
  replaceComment,
} from "@/lib/commentThreads";
import { makeComment, makeReply, makeThread } from "@/lib/testComments";

/** Writes comments like "3 x2[21 22+]": x is a placeholder, + means more. */
function outline(items: Comment[]): string {
  return items
    .map((c) => {
      const replies = c.replies ? outline(c.replies.items) + (c.replies.nextCursor ? "+" : "") : "";
      return `${c.deleted ? "x" : ""}${c.id}${replies ? `[${replies}]` : ""}`;
    })
    .join(" ");
}

const threads = [makeComment({ id: "3" }), makeThread("2", ["21", "22"]), makeComment({ id: "1" })];

describe("commentThreads", () => {
  it("shows a comment once when a page repeats it", () => {
    const more = [makeComment({ id: "1" }), makeComment({ id: "0" })];
    expect(outline(appendComments(threads, more))).toBe("3 2[21 22] 1 0");
  });

  it("puts replies in order around one that was just written", () => {
    // 99 was written here while 23 and 24 were not loaded yet.
    const thread = [makeThread("2", ["21", "22"], {}, "example-cursor"), makeComment({ id: "1" })];
    const written = mergeReplies(thread, "2", [makeReply("99", "2")]);
    expect(outline(written)).toBe("2[21 22 99+] 1");
    const page = ["23", "24"].map((id) => makeReply(id, "2"));
    expect(outline(mergeReplies(written, "2", page, "example-next"))).toBe("2[21 22 23 24 99+] 1");
    const last = ["100", "99"].map((id) => makeReply(id, "2"));
    expect(outline(mergeReplies(written, "2", last, null))).toBe("2[21 22 99 100] 1");
  });

  it("keeps the replies of an edited comment", () => {
    const edited = replaceComment(threads, makeComment({ id: "2", body: "new", replies: null }));
    expect(outline(edited)).toBe("3 2[21 22] 1");
    expect(edited[1]?.body).toBe("new");
    const reply = replaceComment(threads, makeReply("22", "2", { body: "new" }));
    expect(reply[1]?.replies?.items[1]?.body).toBe("new");
  });

  it.each([
    ["a comment without replies", threads, "3", "2[21 22] 1", "2"],
    ["the last comment", threads, "1", "3 2[21 22]", "22"],
    ["a comment with replies", threads, "2", "3 x2[21 22] 1", "2"],
    ["a reply", threads, "21", "3 2[22] 1", "22"],
    ["the last reply", threads, "22", "3 2[21] 1", "1"],
    ["a placeholder's only reply", [makeThread("2", ["21"], { deleted: true }), makeComment()], "21", "1", "1"],
    ["a reply before more", [makeThread("2", ["21"], { deleted: true }, "example-cursor")], "21", "x2[+]", "2"],
    ["the only comment", [makeComment()], "1", "", null],
  ])("removes %s and finds the next focus", (_, before, id, want, focus) => {
    const all = before.flatMap((c) => [c, ...(c.replies?.items ?? [])]);
    const gone = all.find((c) => c.id === id) as Comment;
    const after = removeComment(before, gone);
    expect(outline(after)).toBe(want);
    expect(focusAfterRemoval(before, after, id)).toBe(focus);
  });

  it("empties a placeholder", () => {
    const [placeholder] = removeComment([makeThread("2", ["21"])], makeComment({ id: "2" }));
    expect(placeholder).toMatchObject({ deleted: true, author: null, body: null });
  });
});
