import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, describe, expect, it, vi } from "vitest";

import type { PostPhoto } from "@/lib/api/client";
import {
  addPhotosLabel,
  composerLabel,
  photoTypeRejected,
  postPhotoLimit,
  postSubmitLabel,
  removePhotoLabel,
  retryPhotoAriaLabel,
} from "@/lib/copy";
import { minhAuth } from "@/lib/testAuth";
import { makePhoto, makePost } from "@/lib/testPosts";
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

function errorResponse(status: number, code: string, message: string): Response {
  return jsonResponse({ error: { code, message } }, status);
}

function jpeg(name: string): File {
  return new File(["x"], name, { type: "image/jpeg" });
}

type Deferred = { resolve: (res: Response) => void };

/**
 * A fetch that answers uploads from a script, in order, and records calls.
 * `hold` uploads wait until released, to check that they run one at a time.
 */
function stubApi(uploads: (Response | "hold")[], created?: unknown) {
  const held: Deferred[] = [];
  const calls: { method: string; url: string; body: unknown }[] = [];
  const fetchMock = vi.fn<typeof fetch>((input, init) => {
    const url = String(input);
    const method = init?.method ?? "GET";
    calls.push({ method, url, body: init?.body });
    if (url.endsWith("/v1/post-media") && method === "POST") {
      const next = uploads.shift();
      if (next === "hold") {
        return new Promise<Response>((resolve) => {
          held.push({ resolve });
        });
      }
      return Promise.resolve(next ?? errorResponse(500, "internal_error", "Internal error"));
    }
    if (url.includes("/v1/post-media/") && method === "DELETE") {
      return Promise.resolve(new Response(null, { status: 204 }));
    }
    return Promise.resolve(jsonResponse(created ?? makePost(), 201));
  });
  vi.stubGlobal("fetch", fetchMock);
  return { calls, held };
}

function uploadCalls(calls: { method: string; url: string }[]) {
  return calls.filter((c) => c.method === "POST" && c.url.endsWith("/v1/post-media"));
}

describe("PostComposer photos", () => {
  it("uploads photos one at a time and posts them in order", async () => {
    const a = makePhoto("101");
    const b = makePhoto("102");
    const api = stubApi(["hold", jsonResponse(b, 201)]);
    const onCreated = vi.fn();
    renderAs(<PostComposer onCreated={onCreated} />, minhAuth);

    await userEvent.upload(screen.getByLabelText(addPhotosLabel), [jpeg("a.jpg"), jpeg("b.jpg")]);
    await waitFor(() => {
      expect(uploadCalls(api.calls)).toHaveLength(1);
    });
    // The second waits for the first.
    expect(screen.getByRole("button", { name: postSubmitLabel })).toBeDisabled();
    expect(api.held).toHaveLength(1);
    api.held[0]?.resolve(jsonResponse(a, 201));
    await waitFor(() => {
      expect(uploadCalls(api.calls)).toHaveLength(2);
    });

    // A photo-only post is allowed.
    const submit = screen.getByRole("button", { name: postSubmitLabel });
    await waitFor(() => {
      expect(submit).toBeEnabled();
    });
    await userEvent.click(submit);
    await waitFor(() => {
      expect(onCreated).toHaveBeenCalled();
    });
    const create = api.calls.find((c) => c.url.endsWith("/v1/posts"));
    expect(JSON.parse(String(create?.body))).toEqual({
      body: "",
      privacy: "friends",
      mediaIds: ["101", "102"],
    });
    expect(screen.queryByRole("listitem")).not.toBeInTheDocument();
  });

  it("retries a busy upload without losing the text or other photos", async () => {
    const a = makePhoto("101");
    const b = makePhoto("102");
    const api = stubApi(
      [
        jsonResponse(a, 201),
        errorResponse(503, "media_busy", "We are processing a lot of images right now. Try again in a moment"),
        jsonResponse(b, 201),
      ],
      makePost({ photos: [a, b] }),
    );
    renderAs(<PostComposer onCreated={vi.fn()} />, minhAuth);
    await userEvent.type(screen.getByLabelText(composerLabel), "trip");
    await userEvent.upload(screen.getByLabelText(addPhotosLabel), [jpeg("a.jpg"), jpeg("b.jpg")]);

    expect(await screen.findByRole("alert")).toHaveTextContent("Photo 2: We are processing");
    expect(screen.getByRole("button", { name: postSubmitLabel })).toBeDisabled();
    expect(screen.getByLabelText(composerLabel)).toHaveValue("trip");
    expect(screen.getAllByRole("listitem")).toHaveLength(2);

    await userEvent.click(screen.getByRole("button", { name: retryPhotoAriaLabel(2) }));
    await waitFor(() => {
      expect(screen.getByRole("button", { name: postSubmitLabel })).toBeEnabled();
    });
    expect(screen.queryByRole("alert")).not.toBeInTheDocument();
    await userEvent.click(screen.getByRole("button", { name: postSubmitLabel }));
    const create = api.calls.find((c) => c.url.endsWith("/v1/posts"));
    expect(JSON.parse(String(create?.body))).toMatchObject({ body: "trip", mediaIds: ["101", "102"] });
  });

  it("offers no retry for an invalid image, and removing it allows posting", async () => {
    stubApi([errorResponse(400, "invalid_image", "Image must be JPEG, PNG, or WebP")]);
    renderAs(<PostComposer onCreated={vi.fn()} />, minhAuth);
    await userEvent.type(screen.getByLabelText(composerLabel), "hi");
    await userEvent.upload(screen.getByLabelText(addPhotosLabel), [jpeg("broken.jpg")]);
    expect(await screen.findByRole("alert")).toHaveTextContent("Photo 1: Image must be");
    expect(screen.queryByRole("button", { name: retryPhotoAriaLabel(1) })).not.toBeInTheDocument();
    expect(screen.getByRole("button", { name: postSubmitLabel })).toBeDisabled();

    await userEvent.click(screen.getByRole("button", { name: removePhotoLabel(1) }));
    expect(screen.getByRole("button", { name: postSubmitLabel })).toBeEnabled();
  });

  it("removes an uploaded photo from the server too", async () => {
    const api = stubApi([jsonResponse(makePhoto("101"), 201)]);
    renderAs(<PostComposer onCreated={vi.fn()} />, minhAuth);
    await userEvent.upload(screen.getByLabelText(addPhotosLabel), [jpeg("a.jpg")]);
    const remove = await screen.findByRole("button", { name: removePhotoLabel(1) });
    await waitFor(() => {
      expect(screen.getByRole("button", { name: postSubmitLabel })).toBeEnabled();
    });
    await userEvent.click(remove);
    expect(api.calls.some((c) => c.method === "DELETE" && c.url.endsWith("/v1/post-media/101"))).toBe(true);
    expect(screen.getByRole("button", { name: postSubmitLabel })).toBeDisabled();
  });

  it("rejects other file types and more than 10 photos before uploading", async () => {
    const user = userEvent.setup({ applyAccept: false });
    const photos: (Response | "hold")[] = Array.from({ length: 10 }, (_, i) =>
      jsonResponse(makePhoto(String(200 + i)) satisfies PostPhoto, 201),
    );
    const api = stubApi(photos);
    renderAs(<PostComposer onCreated={vi.fn()} />, minhAuth);
    const input = screen.getByLabelText(addPhotosLabel);

    await user.upload(input, [new File(["<svg/>"], "x.svg", { type: "image/svg+xml" })]);
    expect(screen.getByRole("alert")).toHaveTextContent(photoTypeRejected);
    expect(uploadCalls(api.calls)).toHaveLength(0);

    const eleven = Array.from({ length: 11 }, (_, i) => jpeg(`${i}.jpg`));
    await user.upload(input, eleven);
    expect(screen.getByRole("alert")).toHaveTextContent(postPhotoLimit);
    const list = screen.getByRole("list");
    expect(within(list).getAllByRole("listitem")).toHaveLength(10);
    await waitFor(() => {
      expect(uploadCalls(api.calls)).toHaveLength(10);
    });
    expect(input).toBeDisabled();
  });
});
