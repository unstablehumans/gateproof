import { cva, type VariantProps } from "class-variance-authority";
import type { ComponentProps } from "react";

// Native-button subset of the shadcn/ui button, using GateProof tokens.
const buttonVariants = cva(
  "inline-flex h-8 cursor-pointer items-center justify-center rounded-md text-xs font-medium text-secondary hover:bg-selected hover:text-primary disabled:cursor-not-allowed",
  {
    variants: {
      variant: {
        segment:
          "min-w-9 px-2 aria-pressed:bg-selected aria-pressed:text-accent aria-pressed:font-bold",
        icon: "w-8 border border-control",
      },
    },
    defaultVariants: { variant: "segment" },
  },
);

type ButtonProps = ComponentProps<"button"> &
  VariantProps<typeof buttonVariants>;

export function Button({ variant, className, ...props }: ButtonProps) {
  return (
    <button
      type="button"
      data-slot="button"
      className={buttonVariants({ variant, className })}
      {...props}
    />
  );
}
