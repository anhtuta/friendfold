import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";

import { Note } from "./Note";

describe("Note", () => {
  it("announces an error at once and a success politely", () => {
    render(
      <>
        <Note kind="error">Passwords do not match.</Note>
        <Note kind="success">Profile saved.</Note>
      </>,
    );
    expect(screen.getByRole("alert")).toHaveTextContent("Passwords do not match.");
    expect(screen.getByRole("status")).toHaveTextContent("Profile saved.");
  });
});
