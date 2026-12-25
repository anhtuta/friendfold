import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, describe, expect, it, vi } from "vitest";

import type { AuthState } from "@/components/AuthProvider";
import {
  deletePostConfirm,
  deletePostLabel,
  editPostLabel,
  editPostTextLabel,
  keepPostLabel,
  postEditedLabel,
  postOptionsLabel,
  privacySelectLabel,
  saveEditLabel,
} from "@/lib/copy";
import { lanAuth, minhAuth, signedOutAuth } from "@/lib/testAuth";
import { makePost } from "@/lib/testPosts";

import { AuthContext } from "./AuthProvider";
import { PostItem } from "./PostItem";

afterEach(() => {
  vi.unstubAllGlobals();
});

function jsonResponse(body: unknown, status = 200): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { "Content-Type": "application/json" },
  });
}

function renderItem(auth: AuthState, onDeleted = vi.fn()) {
  render(
    <AuthContext.Provider value={auth}>
      <PostItem post={makePost()} onDeleted={onDeleted} />
    </AuthContext.Provider>,
  );
  return onDeleted;
}

describe("PostItem", () => {
  it("shows the menu only to the author", () => {
    renderItem(lanAuth);
    expect(screen.queryByRole("button", { name: postOptionsLabel })).not.toBeInTheDocument();
    renderItem(signedOutAuth);
    expect(screen.queryByRole("button", { name: postOptionsLabel })).not.toBeInTheDocument();
  });

  it("edits the text and shows Edited", async () => {
    const saved = makePost({ body: "Coffee with Lan!", editedAt: "2026-12-13T08:05:00Z" });
    const fetchMock = vi.fn<typeof fetch>().mockResolvedValue(jsonResponse(saved));
    vi.stubGlobal("fetch", fetchMock);
    renderItem(minhAuth);

    await userEvent.click(screen.getByRole("button", { name: postOptionsLabel }));
    await userEvent.click(screen.getByRole("button", { name: editPostLabel }));
    const text = screen.getByLabelText(editPostTextLabel);
    await userEvent.clear(text);
    await userEvent.type(text, "Coffee with Lan!");
    await userEvent.click(screen.getByRole("button", { name: saveEditLabel }));

    expect(await screen.findByText("Coffee with Lan!")).toBeInTheDocument();
    expect(screen.getByText(postEditedLabel)).toBeInTheDocument();
    const [url, init] = fetchMock.mock.calls[0] ?? [];
    expect(String(url)).toMatch(/\/v1\/posts\/193848201234567893$/);
    expect(init?.method).toBe("PATCH");
    expect(JSON.parse(String(init?.body))).toEqual({ body: "Coffee with Lan!" });
  });

  it("sends only the privacy when only the privacy changed", async () => {
    const fetchMock = vi.fn<typeof fetch>().mockResolvedValue(jsonResponse(makePost({ privacy: "public" })));
    vi.stubGlobal("fetch", fetchMock);
    renderItem(minhAuth);
    await userEvent.click(screen.getByRole("button", { name: postOptionsLabel }));
    await userEvent.click(screen.getByRole("button", { name: editPostLabel }));
    await userEvent.selectOptions(screen.getByLabelText(privacySelectLabel), "public");
    await userEvent.click(screen.getByRole("button", { name: saveEditLabel }));
    expect(await screen.findByRole("img", { name: "Public" })).toBeInTheDocument();
    expect(JSON.parse(String(fetchMock.mock.calls[0]?.[1]?.body))).toEqual({ privacy: "public" });
    expect(screen.queryByText(postEditedLabel)).not.toBeInTheDocument();
  });

  it("asks before deleting", async () => {
    const fetchMock = vi.fn<typeof fetch>().mockResolvedValue(new Response(null, { status: 204 }));
    vi.stubGlobal("fetch", fetchMock);
    const onDeleted = renderItem(minhAuth);

    await userEvent.click(screen.getByRole("button", { name: postOptionsLabel }));
    await userEvent.click(screen.getByRole("button", { name: deletePostLabel }));
    expect(screen.getByText(deletePostConfirm)).toBeInTheDocument();
    await userEvent.click(screen.getByRole("button", { name: keepPostLabel }));
    expect(fetchMock).not.toHaveBeenCalled();
    expect(screen.getByText("Coffee with Lan this morning.")).toBeInTheDocument();

    await userEvent.click(screen.getByRole("button", { name: postOptionsLabel }));
    await userEvent.click(screen.getByRole("button", { name: deletePostLabel }));
    await userEvent.click(screen.getByRole("button", { name: deletePostLabel }));
    expect(fetchMock.mock.calls[0]?.[1]?.method).toBe("DELETE");
    expect(onDeleted).toHaveBeenCalled();
  });

  it("closes the menu with Escape", async () => {
    renderItem(minhAuth);
    const toggle = screen.getByRole("button", { name: postOptionsLabel });
    await userEvent.click(toggle);
    expect(screen.getByRole("button", { name: editPostLabel })).toHaveFocus();
    await userEvent.keyboard("{Escape}");
    expect(screen.queryByRole("button", { name: editPostLabel })).not.toBeInTheDocument();
    expect(toggle).toHaveFocus();
  });
});
