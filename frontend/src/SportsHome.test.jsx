import { render, screen, fireEvent, within } from "@testing-library/react";
import { describe, it, beforeEach, afterEach, expect, vi } from "vitest";
import { MemoryRouter } from "react-router-dom";

import { resetApiMock, mockGetImplementation } from "./test/mocks/apiMock";
import { LocationTracker } from "./test/router";
import SportsHome, { SPORTS } from "./SportsHome";
import { AuthProvider } from "./context/AuthContext";

beforeEach(() => {
  mockGetImplementation((url) => {
    if (url === "/top-balances") {
      return Promise.resolve({ data: { leaders: [] } });
    }

    return Promise.resolve({ data: {} });
  });
});

afterEach(() => {
  resetApiMock();
});

describe("SportsHome", () => {
  it.each(SPORTS)(
    "navigates to %s page when button is clicked",
    async ({ id, label }) => {
      const locationSpy = vi.fn();

      render(
        <MemoryRouter>
          <AuthProvider>
            <LocationTracker onChange={locationSpy} />
            <SportsHome />
          </AuthProvider>
        </MemoryRouter>,
      );

      expect(
        screen.getByRole("link", { name: /support@win-fluence\.com/i })
      ).toBeInTheDocument();

      const buttons = screen.getAllByRole("button");
      const targetButton = buttons.find((button) => {
        try {
          within(button).getByText(label, { exact: true });
          return true;
        } catch (error) {
          return false;
        }
      });

      if (!targetButton) {
        throw new Error(`Could not find button with label ${label}`);
      }

      fireEvent.click(targetButton);

      expect(locationSpy).toHaveBeenLastCalledWith(
        expect.objectContaining({
          pathname: `/sport/${id}`,
        }),
      );
    },
  );
});
