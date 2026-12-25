import { render, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";

vi.mock("next/navigation", () => ({
  useRouter: () => ({ refresh: vi.fn(), replace: vi.fn(), push: vi.fn() }),
}));

import { postNotFoundBody, postNotFoundHeading } from "@/lib/copy";
import { signedOutAuth } from "@/lib/testAuth";
import { makePost } from "@/lib/testPosts";

import { AuthContext } from "./AuthProvider";

import { PostPermalinkPage } from "./PostPermalinkPage";

describe("PostPermalinkPage", () => {
  it("shows the post", () => {
    render(
      <AuthContext.Provider value={signedOutAuth}>
        <PostPermalinkPage post={makePost()} />
      </AuthContext.Provider>,
    );
    expect(screen.getByRole("heading", { level: 1, name: "Post by Minh" })).toBeInTheDocument();
    expect(screen.getByText("Coffee with Lan this morning.")).toBeInTheDocument();
  });

  it("shows one not-found page for missing and hidden posts", () => {
    render(<PostPermalinkPage post={null} />);
    expect(screen.getByRole("heading", { level: 1, name: postNotFoundHeading })).toBeInTheDocument();
    expect(screen.getByText(postNotFoundBody)).toBeInTheDocument();
  });
});
