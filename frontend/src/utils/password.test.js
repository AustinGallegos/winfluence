import { describe, it, expect } from 'vitest'
import { validatePassword, PASSWORD_REQUIREMENTS } from './password'

describe('validatePassword', () => {
  it('returns true for a password with required characters and length', () => {
    expect(validatePassword('Password1')).toBe(true)
  })

  it('returns false when missing an uppercase letter', () => {
    expect(validatePassword('password1')).toBe(false)
  })

  it('returns false when missing a lowercase letter', () => {
    expect(validatePassword('PASSWORD1')).toBe(false)
  })

  it('returns false when missing a number', () => {
    expect(validatePassword('Password')).toBe(false)
  })

  it('returns false when shorter than eight characters', () => {
    expect(validatePassword('Ab1cde')).toBe(false)
  })
})

describe('PASSWORD_REQUIREMENTS', () => {
  it('matches the expected error message', () => {
    expect(PASSWORD_REQUIREMENTS).toBe(
      'Password must be at least 8 characters and include uppercase, lowercase, and a number.'
    )
  })
})
