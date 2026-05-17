import { render, screen, waitFor, fireEvent } from "@testing-library/react";
import { describe, it, expect, afterEach, vi } from "vitest";

vi.mock("../context/AuthContext", () => ({
  useAuthState: vi.fn(),
}));

import { useAuthState } from "../context/AuthContext";

import api, { resetApiMock, mockGetOnce, mockGetErrorOnce } from "../test/mocks/apiMock";
import Ledger from "./Ledger";
import { formatDollars } from "../utils/money";

const mockUseAuthState = useAuthState;

afterEach(() => {
  resetApiMock();
  mockUseAuthState.mockReset();
});

describe("Ledger", () => {
  it("renders transactions with running balances", async () => {
    mockUseAuthState.mockReturnValue({ balance: 250 });

    const transactions = [
      {
        id: 1,
        created_at: "2023-01-01T00:00:00Z",
        type: "Purchase",
        amount: 100,
      },
      {
        id: 2,
        created_at: "2023-01-02T00:00:00Z",
        type: "Bet",
        amount: -40,
      },
    ];
    mockGetOnce({ data: { transactions } });

    render(<Ledger />);

    const date1 = new Date(transactions[0].created_at).toLocaleString();
    const date2 = new Date(transactions[1].created_at).toLocaleString();
    const startingBalance = 250;

    expect(await screen.findByText(date1)).toBeInTheDocument();
    expect(screen.getByText(date2)).toBeInTheDocument();

    const rows = screen.getAllByRole("row");
    expect(rows).toHaveLength(3);

    const firstRowCells = rows[1].querySelectorAll("td");
    expect(firstRowCells[0]).toHaveTextContent(date1);
    expect(firstRowCells[1]).toHaveTextContent("Purchase");
    expect(firstRowCells[2]).toHaveTextContent(formatDollars(100));
    expect(firstRowCells[3]).toHaveTextContent(
      formatDollars(startingBalance),
    );

    const secondRowCells = rows[2].querySelectorAll("td");
    expect(secondRowCells[0]).toHaveTextContent(date2);
    expect(secondRowCells[1]).toHaveTextContent("Bet");
    expect(secondRowCells[2]).toHaveTextContent(formatDollars(-40));
    expect(secondRowCells[3]).toHaveTextContent(
      formatDollars(startingBalance - transactions[0].amount),
    );

    expect(api.get).toHaveBeenCalledWith("/ledger", { params: { offset: 0 } });
  });

  it("loads additional transactions when clicking Load More", async () => {
    mockUseAuthState.mockReturnValue({ balance: 0 });

    const limit = 20;
    const firstBatch = Array.from({ length: limit }, (_, index) => ({
      id: index + 1,
      created_at: `2023-01-${String(index + 1).padStart(2, "0")}T00:00:00Z`,
      type: `Type ${index + 1}`,
      amount: 10,
    }));
    const secondBatch = [
      {
        id: 101,
        created_at: "2023-02-01T00:00:00Z",
        type: "Type 21",
        amount: -5,
      },
      {
        id: 102,
        created_at: "2023-02-02T00:00:00Z",
        type: "Type 22",
        amount: 15,
      },
    ];

    api.get.mockResolvedValueOnce({ data: { transactions: firstBatch } });
    api.get.mockResolvedValueOnce({ data: { transactions: secondBatch } });

    render(<Ledger />);

    const firstDate = new Date(firstBatch[0].created_at).toLocaleString();
    expect(await screen.findByText(firstDate)).toBeInTheDocument();

    const loadMoreButton = await screen.findByRole("button", {
      name: /load more/i,
    });

    fireEvent.click(loadMoreButton);

    const secondDate = new Date(secondBatch[0].created_at).toLocaleString();
    expect(await screen.findByText(secondDate)).toBeInTheDocument();

    expect(api.get).toHaveBeenNthCalledWith(2, "/ledger", {
      params: { offset: firstBatch.length },
    });

    const dataRows = screen.getAllByRole("row").slice(1);
    const renderedTypes = dataRows.map(
      (row) => row.querySelectorAll("td")[1].textContent,
    );
    const expectedTypes = [...firstBatch, ...secondBatch].map((t) => t.type);
    expect(renderedTypes).toEqual(expectedTypes);
  });

  it("hides Load More after an empty batch", async () => {
    mockUseAuthState.mockReturnValue({ balance: 0 });

    const limit = 20;
    const firstBatch = Array.from({ length: limit }, (_, index) => ({
      id: index + 1,
      created_at: `2023-01-${String(index + 1).padStart(2, "0")}T00:00:00Z`,
      type: `Type ${index + 1}`,
      amount: 10,
    }));

    api.get.mockResolvedValueOnce({ data: { transactions: firstBatch } });
    api.get.mockResolvedValueOnce({ data: { transactions: [] } });

    render(<Ledger />);

    const firstDate = new Date(firstBatch[0].created_at).toLocaleString();
    expect(await screen.findByText(firstDate)).toBeInTheDocument();

    const loadMoreButton = await screen.findByRole("button", {
      name: /load more/i,
    });

    fireEvent.click(loadMoreButton);

    await waitFor(() => expect(api.get).toHaveBeenCalledTimes(2));
    expect(api.get).toHaveBeenNthCalledWith(2, "/ledger", {
      params: { offset: firstBatch.length },
    });

    await waitFor(() => {
      expect(screen.queryByRole("button", { name: /load more/i })).toBeNull();
    });

    const rows = screen.getAllByRole("row");
    expect(rows).toHaveLength(firstBatch.length + 1);
  });

  it("renders empty ledger", async () => {
    mockUseAuthState.mockReturnValue({ balance: 0 });

    mockGetOnce({ data: { transactions: [] } });

    render(<Ledger />);

    const table = await screen.findByRole("table");
    expect(table).toBeInTheDocument();
    expect(screen.getAllByRole("row")).toHaveLength(1);
  });

  it("shows error message on fetch failure", async () => {
    mockUseAuthState.mockReturnValue({ balance: 0 });

    mockGetErrorOnce(new Error("fail"));

    render(<Ledger />);

    expect(await screen.findByText("Failed to load ledger")).toBeInTheDocument();
    expect(api.get).toHaveBeenCalledWith("/ledger", { params: { offset: 0 } });
  });
});

