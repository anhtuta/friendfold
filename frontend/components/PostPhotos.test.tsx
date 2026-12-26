import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it } from "vitest";

import {
  closePhotoLabel,
  nextPhotoLabel,
  openPhotoLabel,
  photoViewerLabel,
  previousPhotoLabel,
} from "@/lib/copy";
import { makePhoto, makePost } from "@/lib/testPosts";
import { renderAs } from "@/lib/testRender";

import { PostCard } from "./PostCard";
import { PostPhotos } from "./PostPhotos";

const five = ["1", "2", "3", "4", "5"].map((id) => makePhoto(id));

describe("PostPhotos", () => {
  it("shows four photos and the number of the rest", () => {
    render(<PostPhotos photos={five} alt="Beach day" />);
    const tiles = screen.getAllByRole("button");
    expect(tiles).toHaveLength(4);
    expect(tiles[0]).toHaveAccessibleName(openPhotoLabel(1, 5));
    expect(screen.getByText("+1")).toBeInTheDocument();
    const images = screen.getAllByAltText("Beach day");
    expect(images[0]).toHaveAttribute("src", five[0]?.feed.url);
    expect(images[0]).toHaveAttribute("loading", "lazy");
  });

  it("opens a larger view that works by keyboard", async () => {
    render(<PostPhotos photos={five} alt="Beach day" />);
    const first = screen.getByRole("button", { name: openPhotoLabel(1, 5) });
    first.focus();
    await userEvent.keyboard("{Enter}");

    const dialog = screen.getByRole("dialog", { name: photoViewerLabel(1, 5) });
    expect(screen.getByRole("button", { name: closePhotoLabel })).toHaveFocus();
    expect(screen.getByRole("button", { name: previousPhotoLabel })).toBeDisabled();
    expect(dialog.querySelector("img")).toHaveAttribute("src", five[0]?.full.url);

    await userEvent.keyboard("{ArrowRight}{ArrowRight}");
    expect(screen.getByRole("dialog", { name: photoViewerLabel(3, 5) })).toBeInTheDocument();
    await userEvent.keyboard("{ArrowLeft}");
    expect(screen.getByRole("dialog", { name: photoViewerLabel(2, 5) })).toBeInTheDocument();

    // Tab stays inside the viewer.
    await userEvent.tab();
    expect(screen.getByRole("dialog")).toContainElement(document.activeElement as HTMLElement);
    await userEvent.tab();
    await userEvent.tab();
    expect(screen.getByRole("dialog")).toContainElement(document.activeElement as HTMLElement);

    await userEvent.keyboard("{Escape}");
    expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
    expect(screen.getByRole("button", { name: openPhotoLabel(2, 5) })).toHaveFocus();
  });

  it("reaches the fifth photo from the last tile", async () => {
    render(<PostPhotos photos={five} alt="x" />);
    await userEvent.click(screen.getByRole("button", { name: openPhotoLabel(4, 5) }));
    await userEvent.click(screen.getByRole("button", { name: nextPhotoLabel }));
    expect(screen.getByRole("dialog", { name: photoViewerLabel(5, 5) })).toBeInTheDocument();
    expect(screen.getByRole("button", { name: nextPhotoLabel })).toBeDisabled();
    await userEvent.click(screen.getByRole("button", { name: closePhotoLabel }));
    expect(screen.getByRole("button", { name: openPhotoLabel(4, 5) })).toHaveFocus();
  });

  it("has no previous or next buttons for one photo", async () => {
    render(<PostPhotos photos={[makePhoto("1")]} alt="x" />);
    await userEvent.click(screen.getByRole("button", { name: openPhotoLabel(1, 1) }));
    expect(screen.queryByRole("button", { name: nextPhotoLabel })).not.toBeInTheDocument();
  });
});

describe("PostCard photos", () => {
  it("uses the post text as alternative text", () => {
    renderAs(<PostCard post={makePost({ body: "Lake at dawn", photos: [makePhoto("1")] })} />);
    expect(screen.getByAltText("Lake at dawn")).toBeInTheDocument();
  });

  it("names the author when the post has no text", () => {
    renderAs(<PostCard post={makePost({ body: "", photos: [makePhoto("1")] })} />);
    expect(screen.getByAltText("Photo by Minh")).toBeInTheDocument();
  });

  it("shows no grid for a text post", () => {
    renderAs(<PostCard post={makePost()} />);
    expect(screen.queryByRole("button", { name: /open photo/i })).toBeNull();
  });
});
