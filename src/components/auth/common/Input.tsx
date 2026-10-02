import { InputHTMLAttributes, forwardRef } from "react";

type InputProps = InputHTMLAttributes<HTMLInputElement> & {
  label: string;
  error?: string;
};

const Input = forwardRef<HTMLInputElement, InputProps>(
  ({ label, error, id, ...props }, ref) => {
    return (
      <div className="relative flex flex-col gap-1">
        <label htmlFor={id} className="text-xs font-semibold text-muted-foreground">
          {label}
        </label>
        <input
          ref={ref}
          id={id}
          {...props}
          className={`
          h-11 w-full rounded-lg border px-4 outline-none transition-all
          ${
            error
              ? "border-red-500 focus:ring-red-500"
              : "border-input focus:ring-primary"
          }
          focus:border-transparent focus:ring-2
        `}
        />
        {error && <span className="text-xs text-red-500">{error}</span>}
      </div>
    );
  }
);

Input.displayName = "Input";

export default Input;
