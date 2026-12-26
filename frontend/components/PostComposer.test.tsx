import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, describe, expect, it, vi } from "vitest";

import { composerLabel, postSubmitLabel, privacySelectLabel } from "@/lib/copy";
import { minhAuth } from "@/lib/testAuth";
import { makePost } from "@/lib/testPosts";
import { renderAs } from "@/lib/testRender";

import { PostComposer } from "./PostComposer";

afterEach(() => {
  vi.unstubAllGlobals();
});

function jsonResponse(body: unknown, status = 200): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { "Content-Type": "application/json" },
  });
}

describe("PostComposer", () => {
  it("is disabled while empty and defaults to Friends", async () => {
    renderAs(<PostComposer onCreated={vi.fn()} />, minhAuth);
    expect(screen.getByRole("img", { name: "Minh" })).toBeInTheDocument();
    const submit = screen.getByRole("button", { name: postSubmitLabel });
    expect(submit).toBeDisabled();
    expect(screen.getByLabelText(privacySelectLabel)).toHaveValue("friends");
    await userEvent.type(screen.getByLabelText(composerLabel), "   ");
    expect(submit).toBeDisabled();
    await userEvent.type(screen.getByLabelText(composerLabel), "hi");
    expect(submit).toBeEnabled();
  });

  it("posts the text and privacy, then clears", async () => {
    const created = makePost({ body: "hello", privacy: "public" });
    const fetchMock = vi.fn<typeof fetch>().mockResolvedValue(jsonResponse(created, 201));
    vi.stubGlobal("fetch", fetchMock);
    const onCreated = vi.fn();
    renderAs(<PostComposer onCreated={onCreated} />, minhAuth);
    await userEvent.type(screen.getByLabelText(composerLabel), "hello");
    await userEvent.selectOptions(screen.getByLabelText(privacySelectLabel), "public");
    await userEvent.click(screen.getByRole("button", { name: postSubmitLabel }));

    expect(onCreated).toHaveBeenCalledWith(created);
    const [url, init] = fetchMock.mock.calls[0] ?? [];
    expect(String(url)).toMatch(/\/v1\/posts$/);
    expect(init?.method).toBe("POST");
    expect(JSON.parse(String(init?.body))).toEqual({ body: "hello", privacy: "public" });
    expect(screen.getByLabelText(composerLabel)).toHaveValue("");
  });

  it("keeps the text when posting fails", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn<typeof fetch>().mockResolvedValue(
        jsonResponse({ error: { code: "rate_limited", message: "Too many attempts. Try again later" } }, 429),
      ),
    );
    const onCreated = vi.fn();
    renderAs(<PostComposer onCreated={onCreated} />, minhAuth);
    await userEvent.type(screen.getByLabelText(composerLabel), "keep me");
    await userEvent.click(screen.getByRole("button", { name: postSubmitLabel }));
    expect(await screen.findByRole("alert")).toHaveTextContent("Too many attempts");
    expect(screen.getByLabelText(composerLabel)).toHaveValue("keep me");
    expect(onCreated).not.toHaveBeenCalled();
  });
});
