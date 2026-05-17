import { render, screen, fireEvent, act } from "@testing-library/react";
import { describe, it, expect, afterEach, vi } from "vitest";

import api, { resetApiMock, mockPostOnce, mockPostErrorOnce } from "../test/mocks/apiMock";
import ChangeUsernameForm from "./ChangeUsernameForm";

afterEach(() => {
  vi.clearAllMocks();
  resetApiMock();
});

describe("ChangeUsernameForm", () => {
  it("displays server error message on failure", async () => {
    mockPostErrorOnce({ response: { data: { error: "Username taken" } } });

    render(<ChangeUsernameForm />);

    fireEvent.change(screen.getByPlaceholderText("New Username"), {
      target: { value: "newname" },
    });

    await act(async () => {
      fireEvent.click(screen.getByRole("button", { name: /submit/i }));
    });

    expect(api.post).toHaveBeenCalledWith("/change-username", { username: "newname" });
    expect(screen.getByRole("alert")).toHaveTextContent("Username taken");
  });

  it("displays success message and calls onSuccess", async () => {
    mockPostOnce({});
    const onSuccess = vi.fn();

    render(<ChangeUsernameForm currentUsername="alice" onSuccess={onSuccess} />);

    const input = screen.getByPlaceholderText("New Username");
    expect(input.value).toBe("alice");
    fireEvent.change(input, { target: { value: "bob" } });

    await act(async () => {
      fireEvent.click(screen.getByRole("button", { name: /submit/i }));
    });

    expect(api.post).toHaveBeenCalledWith("/change-username", { username: "bob" });
    expect(onSuccess).toHaveBeenCalledWith("bob");
    expect(screen.getByText("Username updated.")).toBeInTheDocument();
  });
});
