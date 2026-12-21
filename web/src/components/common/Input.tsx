import { forwardRef, useId, type InputHTMLAttributes } from 'react'
import clsx from 'clsx'

interface InputProps extends InputHTMLAttributes<HTMLInputElement> {
  label?: string
  error?: string
  hint?: string
}

const Input = forwardRef<HTMLInputElement, InputProps>(
  ({ label, error, hint, className, id, ...rest }, ref) => {
    const autoId = useId()
    const inputId = id || autoId
    const messageId = error || hint ? `${inputId}-message` : undefined
    return (
      <div className="w-full">
        {label && (
          <label htmlFor={inputId} className="label">
            {label}
          </label>
        )}
        <input
          ref={ref}
          id={inputId}
          aria-invalid={error ? true : undefined}
          aria-describedby={messageId}
          className={clsx('input-base w-full', error && '!border-[var(--color-danger)]', className)}
          {...rest}
        />
        {error ? (
          <p id={messageId} className="field-error" role="alert">
            {error}
          </p>
        ) : hint ? (
          <p id={messageId} className="field-hint">
            {hint}
          </p>
        ) : null}
      </div>
    )
  },
)
Input.displayName = 'Input'
export default Input
