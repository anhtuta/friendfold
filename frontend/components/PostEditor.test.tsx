import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";

import { editPostTextLabel, saveEditLabel } from "@/lib/copy";
import { makePhoto, makePost } from "@/lib/testPosts";

import { PostEditor } from "./PostEditor";

describe("PostEditor", () => {
  it("lets a photo post's text be cleared", async () => {
    render(
      <PostEditor
        post={makePost({ body: "caption", photos: [makePhoto("1")] })}
        onSaved={vi.fn()}
        onCancel={vi.fn()}
      />,
    );
    await userEvent.clear(screen.getByLabelText(editPostTextLabel));
    expect(screen.getByRole("button", { name: saveEditLabel })).toBeEnabled();
  });

  it("keeps a text post from becoming empty", async () => {
    render(<PostEditor post={makePost({ body: "words" })} onSaved={vi.fn()} onCancel={vi.fn()} />);
    await userEvent.clear(screen.getByLabelText(editPostTextLabel));
    expect(screen.getByRole("button", { name: saveEditLabel })).toBeDisabled();
  });
});
