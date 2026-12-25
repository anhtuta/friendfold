import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";

import { postNotFoundBody, postNotFoundHeading } from "@/lib/copy";
import { makePost } from "@/lib/testPosts";

import { PostPermalinkPage } from "./PostPermalinkPage";

describe("PostPermalinkPage", () => {
  it("shows the post", () => {
    render(<PostPermalinkPage post={makePost()} />);
    expect(screen.getByRole("heading", { level: 1, name: "Post by Minh" })).toBeInTheDocument();
    expect(screen.getByText("Coffee with Lan this morning.")).toBeInTheDocument();
  });

  it("shows one not-found page for missing and hidden posts", () => {
    render(<PostPermalinkPage post={null} />);
    expect(screen.getByRole("heading", { level: 1, name: postNotFoundHeading })).toBeInTheDocument();
    expect(screen.getByText(postNotFoundBody)).toBeInTheDocument();
  });
});
