import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";

import { profileRateLimitedBody, profileRateLimitedHeading } from "@/lib/copy";

import { ProfileRateLimited } from "./ProfileRateLimited";

describe("ProfileRateLimited", () => {
  it("asks the visitor to try again later", () => {
    render(<ProfileRateLimited />);
    expect(
      screen.getByRole("heading", { level: 1, name: profileRateLimitedHeading }),
    ).toBeInTheDocument();
    expect(screen.getByText(profileRateLimitedBody)).toBeInTheDocument();
  });
});
