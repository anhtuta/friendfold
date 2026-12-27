import { render, screen } from "@testing-library/react";
import { expect, it } from "vitest";

import { pageNotFoundBody, pageNotFoundHeading } from "@/lib/copy";

import NotFound from "./not-found";

it("says that the page does not exist", () => {
  render(<NotFound />);
  expect(screen.getByRole("heading", { level: 1, name: pageNotFoundHeading })).toBeInTheDocument();
  expect(screen.getByText(pageNotFoundBody)).toBeInTheDocument();
});
