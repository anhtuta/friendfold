import { screen, waitFor, within } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";

import { profileFriendsHeading } from "@/lib/copy";
import { minhAuth } from "@/lib/testAuth";
import { jsonResponse, renderAs } from "@/lib/testRender";

import { HomeSide } from "./HomeSide";

function friendsOf(names: string[], friendCount = names.length) {
  return jsonResponse({
    items: names.map((name, i) => ({
      id: String(i + 1),
      username: name.toLowerCase(),
      displayName: name,
      avatarUrl: null,
      friendsSince: "2026-11-30T08:01:00Z",
    })),
    nextCursor: null,
    friendCount,
  });
}

function stubFetch(answer: () => Promise<Response>) {
  const fetchMock = vi.fn<typeof fetch>(answer);
  vi.stubGlobal("fetch", fetchMock);
  return fetchMock;
}

afterEach(() => {
  vi.unstubAllGlobals();
});

describe("HomeSide", () => {
  it("shows your profile, three friends and a link to all of them", async () => {
    stubFetch(async () => friendsOf(["Lan", "Hoa", "Anh", "Binh"], 24));
    renderAs(<HomeSide />, minhAuth);
    expect(screen.getByRole("link", { name: "Minh" })).toHaveAttribute("href", "/u/minh");
    expect(screen.getByText("@minh")).toBeInTheDocument();

    const all = await screen.findByRole("link", { name: profileFriendsHeading(24) });
    expect(all).toHaveAttribute("href", "/friends");
    const rows = within(screen.getByRole("list")).getAllByRole("link");
    expect(rows.map((row) => row.textContent)).toEqual(["Lan", "Hoa", "Anh"]);
  });

  it.each([
    ["there are no friends", async () => friendsOf([])],
    ["they cannot be loaded", () => Promise.reject(new Error("offline"))],
  ])("leaves out the friends card when %s", async (_, answer) => {
    const fetchMock = stubFetch(answer);
    renderAs(<HomeSide />, minhAuth);
    await waitFor(() => {
      expect(fetchMock).toHaveBeenCalled();
    });
    expect(screen.getByRole("link", { name: "Minh" })).toBeInTheDocument();
    expect(screen.queryByRole("heading")).not.toBeInTheDocument();
    expect(screen.queryByRole("alert")).not.toBeInTheDocument();
  });
});
