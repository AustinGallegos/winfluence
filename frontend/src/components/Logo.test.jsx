import { describe, it, expect, afterEach, vi } from "vitest";
import { render, screen, fireEvent } from "@testing-library/react";
import { useEffect } from "react";

let logoAssetMock;
let routerModule;

vi.mock("../assets/winfluence-logo.png", () => ({
  get default() {
    return logoAssetMock;
  },
}));

async function loadLogo() {
  vi.resetModules();
  routerModule = await import("react-router-dom");
  const module = await import("./Logo.jsx");
  return module.default;
}

afterEach(() => {
  logoAssetMock = undefined;
});

describe("Logo", () => {
  it("renders the image logo and navigates home when clicked", async () => {
    logoAssetMock = "mock-logo-path.png";
    const Logo = await loadLogo();
    const { MemoryRouter, useLocation } = routerModule;
    const locationSpy = vi.fn();
    const Tracker = () => {
      const location = useLocation();

      useEffect(() => {
        locationSpy(location);
      }, [location]);

      return null;
    };

    render(
      <MemoryRouter>
        <Tracker />
        <Logo />
      </MemoryRouter>,
    );

    const link = screen.getByRole("link", { name: /winfluence home/i });
    const image = screen.getByRole("img", { name: /winfluence logo/i });

    expect(image).toBeInTheDocument();
    expect(image.getAttribute("src")).toBe("mock-logo-path.png");

    fireEvent.click(link);

    expect(locationSpy).toHaveBeenLastCalledWith(
      expect.objectContaining({ pathname: "/" }),
    );
  });

  it("renders the text fallback when the logo asset is not a string", async () => {
    logoAssetMock = { src: "non-string-logo" };
    const Logo = await loadLogo();
    const { MemoryRouter, useLocation } = routerModule;
    const locationSpy = vi.fn();
    const Tracker = () => {
      const location = useLocation();

      useEffect(() => {
        locationSpy(location);
      }, [location]);

      return null;
    };

    render(
      <MemoryRouter>
        <Tracker />
        <Logo />
      </MemoryRouter>,
    );

    const link = screen.getByRole("link", { name: /winfluence home/i });
    expect(link).toBeInTheDocument();
    expect(screen.queryByRole("img", { name: /winfluence logo/i })).toBeNull();

    const fallbackText = screen.getByText("Winfluence");
    expect(fallbackText).toBeInTheDocument();
    expect(fallbackText).toHaveClass("appLogoText");

    expect(locationSpy).toHaveBeenCalledTimes(1);
    expect(locationSpy).toHaveBeenLastCalledWith(
      expect.objectContaining({ pathname: "" }),
    );
  });
});
