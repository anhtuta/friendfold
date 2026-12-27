import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";

import { Avatar } from "./Avatar";
import { CoverPhoto } from "./CoverPhoto";

const minh = "193848201234567890";

describe("Avatar", () => {
  it("keeps a person's color at every size and after a name change", () => {
    render(
      <>
        <Avatar userId={minh} displayName="Minh" src={null} size="sm" />
        <Avatar userId={minh} displayName="Minh Anh" src={null} size="xl" />
      </>,
    );
    const paper = screen.getByRole("img", { name: "Minh" }).getAttribute("data-paper");
    expect(paper).toBeTruthy();
    expect(screen.getByRole("img", { name: "Minh Anh" })).toHaveAttribute("data-paper", paper);
  });

  it("shows the photo without a color when there is one", () => {
    render(
      <Avatar userId={minh} displayName="Minh" src="http://localhost:8080/example.jpg" size="md" />,
    );
    const photo = screen.getByRole("img", { name: "Minh" });
    expect(photo).toHaveAttribute("src", "http://localhost:8080/example.jpg");
    expect(photo).not.toHaveAttribute("data-paper");
  });
});

describe("CoverPhoto", () => {
  it("has the same color as the person's avatar", () => {
    const { container } = render(
      <>
        <Avatar userId={minh} displayName="Minh" src={null} size="xl" />
        <CoverPhoto userId={minh} displayName="Minh" src={null} />
      </>,
    );
    const [avatar, cover] = container.querySelectorAll("[data-paper]");
    expect(cover?.getAttribute("data-paper")).toBe(avatar?.getAttribute("data-paper"));
  });
});
