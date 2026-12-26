import { screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, describe, expect, it, vi } from "vitest";

import { likeButtonName, likeError, signInToLikeLabel } from "@/lib/copy";
import { lanAuth, signedOutAuth } from "@/lib/testAuth";
import { makePost } from "@/lib/testPosts";
import { jsonResponse, renderAs } from "@/lib/testRender";

import { LikeButton } from "./LikeButton";

afterEach(() => {
  vi.unstubAllGlobals();
});

function stubFetch() {
  const fetchMock = vi.fn<typeof fetch>();
  vi.stubGlobal("fetch", fetchMock);
  return fetchMock;
}

const button = () => screen.getByRole("button");

describe("LikeButton", () => {
  it("likes and unlikes, and shows the server's count", async () => {
    const fetchMock = stubFetch()
      .mockResolvedValueOnce(jsonResponse({ likeCount: 6, likedByMe: true })) // others liked it too
      .mockResolvedValueOnce(jsonResponse({ likeCount: 5, likedByMe: false }));
    renderAs(<LikeButton post={makePost({ likeCount: 2 })} />, lanAuth);
    expect(button()).toHaveAttribute("aria-pressed", "false");
    expect(button()).toHaveAccessibleName(likeButtonName(2));

    await userEvent.click(button());
    expect(button()).toHaveAttribute("aria-pressed", "true");
    await waitFor(() => {
      expect(button()).toHaveAccessibleName(likeButtonName(6));
    });

    button().focus();
    await userEvent.keyboard("{Enter}");
    await waitFor(() => {
      expect(button()).toHaveAccessibleName(likeButtonName(5));
    });
    expect(button()).toHaveAttribute("aria-pressed", "false");
    expect(fetchMock.mock.calls.map(([url, init]) => [String(url), init?.method])).toEqual([
      [expect.stringMatching(/\/v1\/posts\/193848201234567893\/like$/), "PUT"],
      [expect.stringMatching(/\/v1\/posts\/193848201234567893\/like$/), "DELETE"],
    ]);
  });

  it("changes at once and goes back if the request fails", async () => {
    let fail: (err: Error) => void = () => {};
    stubFetch().mockReturnValue(
      new Promise((_, reject) => {
        fail = reject;
      }),
    );
    renderAs(<LikeButton post={makePost({ likeCount: 2 })} />, lanAuth);
    await userEvent.click(button());
    expect(button()).toHaveAccessibleName(likeButtonName(3));
    fail(new TypeError("offline"));
    expect(await screen.findByRole("alert")).toHaveTextContent(likeError);
    expect(button()).toHaveAccessibleName(likeButtonName(2));
    expect(button()).toHaveAttribute("aria-pressed", "false");
  });

  it("shows why the server refused", async () => {
    const message = "Too many attempts. Try again later";
    stubFetch().mockResolvedValue(jsonResponse({ error: { code: "rate_limited", message } }, 429));
    renderAs(<LikeButton post={makePost()} />, lanAuth);
    await userEvent.click(button());
    expect(await screen.findByRole("alert")).toHaveTextContent(message);
  });

  it("sends one request at a time and ends with the last click", async () => {
    const answers: ((res: Response) => void)[] = [];
    const fetchMock = stubFetch().mockImplementation(
      () =>
        new Promise((resolve) => {
          answers.push(resolve);
        }),
    );
    renderAs(<LikeButton post={makePost()} />, lanAuth);
    // Like, unlike, like, unlike while the first request is still running.
    for (let i = 0; i < 4; i++) {
      await userEvent.click(button());
    }
    expect(fetchMock).toHaveBeenCalledTimes(1);
    answers[0]?.(jsonResponse({ likeCount: 1, likedByMe: true }));
    await waitFor(() => {
      expect(fetchMock).toHaveBeenCalledTimes(2);
    });
    expect(fetchMock.mock.calls[1]?.[1]?.method).toBe("DELETE");
    answers[1]?.(jsonResponse({ likeCount: 0, likedByMe: false }));
    await waitFor(() => {
      expect(button()).toHaveAccessibleName(likeButtonName(0));
    });
    expect(button()).toHaveAttribute("aria-pressed", "false");
    expect(fetchMock).toHaveBeenCalledTimes(2);
  });

  it("checks the session again after a 401", async () => {
    stubFetch().mockResolvedValue(
      jsonResponse({ error: { code: "unauthenticated", message: "Authentication required" } }, 401),
    );
    const refresh = vi.fn(async () => {});
    renderAs(<LikeButton post={makePost()} />, { ...lanAuth, refresh });
    await userEvent.click(button());
    await waitFor(() => {
      expect(refresh).toHaveBeenCalled();
    });
  });

  it("shows signed-out visitors the count and a sign-in link", () => {
    renderAs(<LikeButton post={makePost({ likeCount: 1 })} />, signedOutAuth);
    expect(screen.queryByRole("button")).not.toBeInTheDocument();
    expect(screen.getByText("1 like")).toBeInTheDocument();
    expect(screen.getByRole("link", { name: signInToLikeLabel })).toHaveAttribute("href", "/login");
  });
});
