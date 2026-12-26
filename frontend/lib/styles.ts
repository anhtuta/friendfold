/**
 * The one set of button, link, field and card styles (Controls on the design
 * canvas). Focus rings are in app/globals.css. For messages use Note.
 */

const button =
  "inline-flex cursor-pointer items-center justify-center gap-2 rounded-full border-2 text-center font-semibold";

// aria-disabled is for buttons that must keep keyboard focus while they work.
const disabled =
  "disabled:cursor-not-allowed disabled:border-dashed disabled:border-border disabled:bg-transparent disabled:text-subtle aria-disabled:cursor-not-allowed aria-disabled:border-dashed aria-disabled:border-border aria-disabled:bg-transparent aria-disabled:text-subtle";

const regular = `${button} ${disabled} min-h-11 px-4.5 py-2 text-[15px] leading-6`;
const large = `${button} ${disabled} min-h-13 px-7 py-2.5 text-[17px] leading-6`;

const primary = "border-edge bg-accent text-on-accent hover:opacity-90";

/** The main action of a card or row. */
export const primaryButtonClass = `${regular} ${primary}`;

/** The submit button of a form page. */
export const submitButtonClass = `${large} ${primary}`;

export const secondaryButtonClass = `${regular} border-raised bg-raised text-foreground hover:border-field`;

/** Backs out of something, such as Cancel. */
export const quietButtonClass = `${regular} border-field bg-transparent text-foreground hover:border-foreground`;

/** The first step of something destructive. */
export const dangerButtonClass = `${regular} border-danger bg-transparent text-danger hover:bg-inset`;

/** Confirms something destructive. */
export const dangerConfirmButtonClass = `${regular} border-danger bg-danger text-on-danger hover:opacity-90`;

export const linkClass =
  "font-semibold text-link underline underline-offset-3 hover:text-foreground disabled:opacity-60";

/** A person's name that links to their profile. */
export const nameLinkClass =
  "font-semibold text-foreground underline-offset-3 hover:underline";

/** A label around its field. The field needs a top margin. */
export const labelClass = "block text-[15px] leading-5 font-semibold text-foreground";

const field =
  "block w-full rounded-[14px] border-2 px-3.5 py-2.5 text-base font-normal text-foreground placeholder:text-subtle aria-invalid:border-danger";

export const fieldClass = `${field} border-field bg-inset`;

/** A field that cannot be changed now. */
export const lockedFieldClass = `${field} border-raised bg-raised`;

export const selectClass =
  "h-11 rounded-full border-2 border-field bg-surface px-3 text-[15px] font-semibold text-foreground disabled:cursor-not-allowed disabled:border-dashed disabled:border-border disabled:text-subtle";

/** A short error inside a card. For errors of a form or page use Note. */
export const errorTextClass = "text-[15px] leading-[22px] font-semibold text-danger";

export const cardClass = "rounded-3xl bg-surface p-5";
