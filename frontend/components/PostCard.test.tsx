import { screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";

import { postEditedLabel } from "@/lib/copy";
import { makePost } from "@/lib/testPosts";
import { renderAs } from "@/lib/testRender";

import { PostCard } from "./PostCard";

describe("PostCard", () => {
  it("shows the author, time, privacy and text", () => {
    renderAs(<PostCard post={makePost()} />);
    expect(screen.getByRole("link", { name: "Minh" })).toHaveAttribute("href", "/u/minh");
    const time = screen.getByText((_, el) => el?.tagName === "TIME");
    expect(time).toHaveAttribute("dateTime", "2026-12-13T08:00:00Z");
    expect(time.closest("a")).toHaveAttribute("href", "/p/193848201234567893");
    expect(screen.getByRole("img", { name: "Friends" })).toBeInTheDocument();
    expect(screen.getByText("Coffee with Lan this morning.")).toBeInTheDocument();
    expect(screen.queryByText(postEditedLabel)).not.toBeInTheDocument();
  });

  it("names every privacy setting", () => {
    for (const [privacy, name] of [
      ["public", "Public"],
      ["onlyMe", "Only me"],
    ] as const) {
      const { unmount } = renderAs(<PostCard post={makePost({ privacy })} />);
      expect(screen.getByRole("img", { name })).toBeInTheDocument();
      unmount();
    }
  });

  it("marks an edited post", () => {
    renderAs(<PostCard post={makePost({ editedAt: "2026-12-13T08:05:00Z" })} />);
    expect(screen.getByText(postEditedLabel)).toBeInTheDocument();
  });

  it("keeps line breaks and shows markup as plain text", () => {
    const body = "line one\nline two <b>not bold</b>";
    const { container } = renderAs(<PostCard post={makePost({ body })} />);
    const text = screen.getByText(/line one/);
    expect(text.textContent).toBe(body);
    expect(text).toHaveClass("whitespace-pre-wrap");
    expect(container.querySelector("b")).toBeNull();
  });
});
