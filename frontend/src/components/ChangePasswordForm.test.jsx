import { render, screen, fireEvent, act } from "@testing-library/react";
import { describe, it, expect, afterEach, vi } from "vitest";

import api, { resetApiMock, mockPostOnce, mockPostErrorOnce } from "../test/mocks/apiMock";
import ChangePasswordForm from "./ChangePasswordForm";
import { PASSWORD_REQUIREMENTS } from "../utils/password";

afterEach(() => {
  vi.clearAllMocks();
  resetApiMock();
});

describe("ChangePasswordForm", () => {
  it("shows validation error for invalid password", async () => {
    render(<ChangePasswordForm />);

    fireEvent.change(screen.getByPlaceholderText("Current Password"), {
      target: { value: "OldPass1" },
    });
    fireEvent.change(screen.getByPlaceholderText("New Password"), {
      target: { value: "short" },
    });
    fireEvent.change(screen.getByPlaceholderText("Confirm New Password"), {
      target: { value: "short" },
    });

    await act(async () => {
      fireEvent.click(screen.getByRole("button", { name: /submit/i }));
    });

    expect(api.post).not.toHaveBeenCalled();
    expect(screen.getByRole("alert")).toHaveTextContent(PASSWORD_REQUIREMENTS);
  });

  it("shows error when passwords do not match", async () => {
    render(<ChangePasswordForm />);

    fireEvent.change(screen.getByPlaceholderText("Current Password"), {
      target: { value: "OldPass1" },
    });
    fireEvent.change(screen.getByPlaceholderText("New Password"), {
      target: { value: "Password1" },
    });
    fireEvent.change(screen.getByPlaceholderText("Confirm New Password"), {
      target: { value: "Password2" },
    });

    await act(async () => {
      fireEvent.click(screen.getByRole("button", { name: /submit/i }));
    });

    expect(api.post).not.toHaveBeenCalled();
    expect(screen.getByRole("alert")).toHaveTextContent("Passwords do not match.");
  });

  it("displays server error message on failure", async () => {
    mockPostErrorOnce({ response: { data: { error: "Bad request" } } });

    render(<ChangePasswordForm />);

    fireEvent.change(screen.getByPlaceholderText("Current Password"), {
      target: { value: "OldPass1" },
    });
    fireEvent.change(screen.getByPlaceholderText("New Password"), {
      target: { value: "Password1" },
    });
    fireEvent.change(screen.getByPlaceholderText("Confirm New Password"), {
      target: { value: "Password1" },
    });

    await act(async () => {
      fireEvent.click(screen.getByRole("button", { name: /submit/i }));
    });

    expect(api.post).toHaveBeenCalledWith("/change-password", {
      old_password: "OldPass1",
      new_password: "Password1",
    });
    expect(screen.getByRole("alert")).toHaveTextContent("Bad request");
  });

  it("clears form and reloads page on success", async () => {
    vi.useFakeTimers();
    mockPostOnce({});

    const originalLocation = window.location;
    const reload = vi.fn();
    Object.defineProperty(window, "location", {
      writable: true,
      value: { ...originalLocation, reload },
    });

    render(<ChangePasswordForm />);

    fireEvent.change(screen.getByPlaceholderText("Current Password"), {
      target: { value: "OldPass1" },
    });
    fireEvent.change(screen.getByPlaceholderText("New Password"), {
      target: { value: "Password1" },
    });
    fireEvent.change(screen.getByPlaceholderText("Confirm New Password"), {
      target: { value: "Password1" },
    });

    await act(async () => {
      fireEvent.click(screen.getByRole("button", { name: /submit/i }));
    });

    expect(api.post).toHaveBeenCalledWith("/change-password", {
      old_password: "OldPass1",
      new_password: "Password1",
    });
    expect(
      screen.getByText("Password changed. Please log in again.")
    ).toBeInTheDocument();
    expect(screen.getByPlaceholderText("Current Password").value).toBe("");
    expect(screen.getByPlaceholderText("New Password").value).toBe("");
    expect(screen.getByPlaceholderText("Confirm New Password").value).toBe("");

    await act(async () => {
      await vi.runAllTimersAsync();
    });

    expect(reload).toHaveBeenCalled();

    Object.defineProperty(window, "location", {
      writable: true,
      value: originalLocation,
    });

    vi.useRealTimers();
  });
});

