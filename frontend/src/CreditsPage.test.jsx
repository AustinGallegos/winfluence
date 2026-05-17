import { render, screen, fireEvent } from "@testing-library/react";
import { describe, it, expect, vi } from "vitest";
import { MemoryRouter } from "react-router-dom";

vi.mock("./components/BuyCreditsPage.jsx", () => ({
  default: ({ onBack }) => (
    <button type="button" onClick={onBack}>
      Back
    </button>
  ),
}));

import CreditsPage from "./CreditsPage.jsx";
import { LocationTracker } from "./test/router";

describe("CreditsPage", () => {
  it("navigates to the provided origin when returning from the credits page", () => {
    const locationSpy = vi.fn();

    render(
      <MemoryRouter
        initialEntries={[{ pathname: "/credits", state: { from: "/return-here" } }]}
      >
        <LocationTracker onChange={locationSpy} />
        <CreditsPage />
      </MemoryRouter>,
    );

    fireEvent.click(screen.getByRole("button", { name: /back/i }));

    expect(locationSpy).toHaveBeenLastCalledWith(
      expect.objectContaining({ pathname: "/return-here" }),
    );
  });

  it("falls back to the home page when no origin is provided", () => {
    const locationSpy = vi.fn();

    render(
      <MemoryRouter initialEntries={["/credits"]}>
        <LocationTracker onChange={locationSpy} />
        <CreditsPage />
      </MemoryRouter>,
    );

    fireEvent.click(screen.getByRole("button", { name: /back/i }));

    expect(locationSpy).toHaveBeenLastCalledWith(
      expect.objectContaining({ pathname: "/" }),
    );
  });
});
