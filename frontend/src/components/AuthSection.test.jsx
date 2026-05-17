import { render, screen, fireEvent } from '@testing-library/react'
import { describe, it, expect, vi, afterEach, beforeEach } from 'vitest'
import { MemoryRouter } from 'react-router-dom'
import { useEffect } from 'react'

const { mockNavigate } = vi.hoisted(() => ({
  mockNavigate: vi.fn(),
}))

vi.mock('react-router-dom', async () => {
  const actual = await vi.importActual('react-router-dom')
  return {
    ...actual,
    useNavigate: () => mockNavigate,
  }
})

import AuthSection from './AuthSection'
import { AuthProvider, useAuthDispatch } from '../context/AuthContext'

function LoginWrapper({ children }) {
  const dispatch = useAuthDispatch()
  useEffect(() => {
    dispatch({
      type: 'LOGIN_SUCCESS',
      username: 'john',
      email: 'john@example.com',
      balance: 100,
      csrfToken: 'token',
    })
  }, [dispatch])
  return children
}

beforeEach(() => {
  mockNavigate.mockReset()
})

afterEach(() => {
})

describe('AuthSection', () => {
  it('renders marketing copy when logged out', () => {
    render(
      <MemoryRouter>
        <AuthProvider>
          <AuthSection />
        </AuthProvider>
      </MemoryRouter>
    )

    expect(screen.getByText('Welcome to Winfluence')).toBeInTheDocument()
    expect(
      screen.getByText(
        'Influence the odds, and win. Sign in to prove to the world you know sports best.'
      )
    ).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Sign In' })).toBeInTheDocument()
    expect(
      screen.getByRole('button', { name: 'Create Account' })
    ).toBeInTheDocument()
  })

  it('renders sport-specific marketing copy when sport is provided', () => {
    render(
      <MemoryRouter>
        <AuthProvider>
          <AuthSection sport="nascar" />
        </AuthProvider>
      </MemoryRouter>
    )

    expect(
      screen.getByText(
        'Influence the odds, and win. Sign in to prove to the world you know NASCAR best.'
      )
    ).toBeInTheDocument()
  })

  it('includes league article when configured', () => {
    render(
      <MemoryRouter>
        <AuthProvider>
          <AuthSection sport="nfl" />
        </AuthProvider>
      </MemoryRouter>
    )

    expect(
      screen.getByText(
        'Influence the odds, and win. Sign in to prove to the world you know the NFL best.'
      )
    ).toBeInTheDocument()
  })

  it('navigates to the login page when Sign In is clicked', () => {
    render(
      <MemoryRouter>
        <AuthProvider>
          <AuthSection />
        </AuthProvider>
      </MemoryRouter>
    )

    fireEvent.click(screen.getByRole('button', { name: 'Sign In' }))
    expect(mockNavigate).toHaveBeenCalledWith('/login')
  })

  it('navigates to the signup page when Create Account is clicked', () => {
    render(
      <MemoryRouter>
        <AuthProvider>
          <AuthSection />
        </AuthProvider>
      </MemoryRouter>
    )

    fireEvent.click(screen.getByRole('button', { name: 'Create Account' }))
    expect(mockNavigate).toHaveBeenCalledWith('/signup')
  })

  it('renders nothing when the user is logged in', () => {
    const { container } = render(
      <MemoryRouter>
        <AuthProvider>
          <LoginWrapper>
            <AuthSection />
          </LoginWrapper>
        </AuthProvider>
      </MemoryRouter>
    )

    expect(container).toBeEmptyDOMElement()
  })
})
