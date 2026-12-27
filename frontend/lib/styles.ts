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

/** The page and the header: up to 1072px of content, with side margins. */
export const pageWidthClass = "mx-auto w-full max-w-[1120px] px-6";

/** Pages with one 720px column, such as Friends and a single post. */
export const columnWidthClass = "mx-auto w-full max-w-3xl px-6";

/** Makes a button narrower. Only for the header, where space is short. */
export const compactClass = "px-3.5!";

const navLink =
  "flex min-h-11 items-center gap-2 rounded-full px-4 py-2 text-[15px] leading-6 font-semibold";

export const navLinkClass = `${navLink} text-foreground hover:bg-surface`;

/** The link to the page the user is on. Set aria-current too. */
export const currentNavLinkClass = `${navLink} bg-accent text-on-accent`;

export const menuPanelClass = "rounded-[20px] border border-field bg-surface p-2";

export const menuItemClass =
  "block w-full cursor-pointer rounded-xl px-3 py-2.5 text-left text-[15px] leading-6 font-semibold text-foreground hover:bg-raised aria-disabled:cursor-not-allowed aria-disabled:text-subtle";

/** The text of a page that only says one thing, such as "not found". */
export const statusTextClass = "max-w-130 text-[19px] leading-[30px] text-muted";

/** Small print next to a form, such as "Need an account?". */
export const promptClass = "text-base leading-[26px] text-muted";

/**
 * The yellow ground of Welcome, the account illustration and the email
 * reminder. globals.css makes focus rings dark on it.
 */
export const accentGroundClass = "bg-accent text-on-accent";

const onAccentPrimary = "border-on-accent bg-on-accent text-white hover:opacity-90";

/** The main link on the yellow ground. */
export const onAccentPrimaryLinkClass = `${button} ${onAccentPrimary} min-h-13 px-7 py-2.5 text-[17px] leading-6`;

/** The second link on the yellow ground. */
export const onAccentOutlineLinkClass = `${button} min-h-13 border-on-accent px-7 py-2.5 text-[17px] leading-6 text-on-accent hover:bg-on-accent hover:text-white`;

/** A small button on the yellow ground. */
export const onAccentButtonClass = `${button} ${onAccentPrimary} min-h-11 px-4.5 py-2 text-[15px] leading-6 disabled:cursor-not-allowed disabled:border-dashed disabled:bg-transparent disabled:text-on-accent`;
