import { forwardRef, type InputHTMLAttributes } from 'react'
import clsx from 'clsx'

interface InputProps extends InputHTMLAttributes<HTMLInputElement> {
  label?: string
  error?: string
  hint?: string
}

const Input = forwardRef<HTMLInputElement, InputProps>(
  ({ label, error, hint, className, ...rest }, ref) => {
    return (
      <div className="w-full">
        {label && <label className="label">{label}</label>}
        <input
          ref={ref}
          className={clsx('input-base w-full', error && '!border-[var(--color-danger)]', className)}
          {...rest}
        />
        {error ? (
          <p className="field-error">{error}</p>
        ) : hint ? (
          <p className="field-hint">{hint}</p>
        ) : null}
      </div>
    )
  },
)
Input.displayName = 'Input'
export default Input
