import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render, screen, waitFor } from '@testing-library/react';
import { App } from './App';

vi.stubGlobal('fetch', vi.fn());

describe('App', () => {
  beforeEach(() => {
    vi.clearAllMocks();
  });

  it('renders the header', () => {
    vi.mocked(fetch).mockResolvedValue(
      new Response(JSON.stringify({ status: 'SERVING' }), {
        status: 200,
        headers: { 'Content-Type': 'application/json' },
      }),
    );
    render(<App />);
    expect(screen.getByText('Project-T')).toBeTruthy();
  });

  it('shows health status on success', async () => {
    vi.mocked(fetch).mockResolvedValue(
      new Response(JSON.stringify({ status: 'SERVING' }), {
        status: 200,
        headers: { 'Content-Type': 'application/json' },
      }),
    );
    render(<App />);
    await waitFor(() => {
      expect(screen.getByTestId('health-status')).toBeTruthy();
    });
  });

  it('shows error on failure', async () => {
    vi.mocked(fetch).mockRejectedValue(new Error('network error'));
    render(<App />);
    await waitFor(() => {
      expect(screen.getByRole('alert')).toBeTruthy();
    });
  });
});
