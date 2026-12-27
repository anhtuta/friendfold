import { render } from "@testing-library/react";
import { describe, expect, it } from "vitest";

import { PaperDolls } from "./PaperDolls";

describe("PaperDolls", () => {
  it("is hidden from screen readers", () => {
    const { container } = render(<PaperDolls dolls={["blue", "coral"]} />);
    expect(container.querySelector("svg")).toHaveAttribute("aria-hidden", "true");
    expect(container).toHaveTextContent("");
  });

  it("draws one doll per color, and an outline for a missing one", () => {
    const { container } = render(<PaperDolls dolls={["blue", "missing", "green"]} />);
    const papers = [...container.querySelectorAll("[data-paper]")];
    expect(papers.map((doll) => doll.getAttribute("data-paper"))).toEqual(["blue", "green"]);
    expect(container.querySelectorAll("[stroke-dasharray]")).toHaveLength(1);
    expect(container.querySelector("svg")).toHaveAttribute("viewBox", "0 10 300 190");
  });
});
