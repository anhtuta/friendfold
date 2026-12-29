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

/** A label that looks like a button. The file input inside is the real control. */
export const fileButtonClass = `${secondaryButtonClass} has-focus-visible:outline-3 has-focus-visible:outline-offset-3 has-focus-visible:outline-focus has-disabled:cursor-not-allowed has-disabled:border-dashed has-disabled:border-border has-disabled:bg-transparent has-disabled:text-subtle`;

/** Backs out of something, such as Cancel. */
export const quietButtonClass = `${regular} border-field bg-transparent text-foreground hover:border-foreground`;

/** The first step of something destructive. */
export const dangerButtonClass = `${regular} border-danger bg-transparent text-danger hover:bg-inset`;

/** Confirms something destructive. */
export const dangerConfirmButtonClass = `${regular} border-danger bg-danger text-on-danger hover:opacity-90`;

export const linkClass =
  "font-semibold text-link underline underline-offset-3 hover:text-foreground disabled:opacity-60";

/** A button or link without a border, such as "Mark all as read". */
export const textButtonClass =
  "min-h-11 cursor-pointer rounded-full px-3 py-2 text-[15px] leading-6 font-semibold whitespace-nowrap text-link hover:text-foreground aria-disabled:cursor-not-allowed aria-disabled:text-subtle";

/** A person's name that links to their profile. */
const nameLink = "min-w-0 wrap-anywhere text-foreground underline-offset-3 hover:underline";

export const nameLinkClass = `${nameLink} font-semibold`;

/** The author of a post. */
export const postAuthorClass = `${nameLink} text-[17px] leading-6 font-bold`;

/** The author of a comment. */
export const commentAuthorClass = `${nameLink} text-[15px] leading-[22px] font-bold`;

/** A label around its field, or a title above a photo. What follows needs a top margin. */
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

export const cardClass = "card-line rounded-3xl bg-surface p-5";

/** A card with a form in it. */
export const formCardClass = "flex flex-col gap-5 card-line rounded-3xl bg-surface p-5 sm:p-7";

/** The heading of a card or of a section on a page. */
export const cardHeadingClass =
  "text-2xl leading-[30px] font-bold tracking-[-0.01em] text-foreground";

const pill =
  "inline-flex min-h-11 cursor-pointer items-center gap-2 rounded-full border-2 px-3.5 py-1.5 text-[15px] leading-6 font-semibold";

/** Like and Comment under a post. */
export const postActionClass = `${pill} border-raised bg-raised text-foreground hover:border-field`;

export const likedActionClass = `${pill} border-like-surface bg-like-surface text-like hover:border-like`;

/** The small Reply button under a comment. */
export const replyButtonClass =
  "min-h-9 cursor-pointer rounded-full px-3 py-1 text-sm font-bold text-link underline-offset-3 hover:underline";

const iconButton =
  "flex flex-none cursor-pointer items-center justify-center rounded-full text-muted hover:bg-raised hover:text-foreground";

/** A button that is only an icon. It needs an aria-label. */
export const iconButtonClass = `${iconButton} h-11 w-11`;

/** For the options of a comment. */
export const smallIconButtonClass = `${iconButton} h-9 w-9`;

/** What a comment says, or the form that edits it. */
export const bubbleClass = "min-w-0 rounded-[20px] bg-raised px-4 pt-2.5 pb-3";

/** Buttons on a photo that is being added to a post. */
export const photoButtonClass =
  "flex h-8 min-w-8 cursor-pointer items-center justify-center rounded-full bg-background text-sm font-semibold text-foreground hover:bg-raised disabled:cursor-not-allowed disabled:opacity-60";

export const photoRetryButtonClass =
  "h-8 cursor-pointer rounded-full bg-accent px-2.5 text-sm font-semibold text-on-accent hover:opacity-90 disabled:cursor-not-allowed disabled:opacity-60";

/** A heading that is also a link. */
export const headingLinkClass = "text-foreground underline-offset-3 hover:underline";

/** The name of the page or person. Add the size. */
export const pageHeadingClass = "font-extrabold tracking-[-0.02em] text-balance wrap-anywhere";

/** The heading of Friends and of the settings pages. */
export const largePageHeadingClass = `${pageHeadingClass} text-[44px] leading-[1.08]`;

const tab =
  "min-h-11 flex-auto cursor-pointer rounded-full px-4.5 py-2 text-[15px] leading-6 font-semibold";

export const tabListClass = "flex flex-wrap gap-1 rounded-[28px] bg-surface p-1.5";

export function tabClass(selected: boolean): string {
  return `${tab} ${selected ? "bg-accent text-on-accent" : "text-foreground hover:bg-raised"}`;
}

const twoColumns = "grid items-start gap-6";

/** Under pageWidthClass: a wide column and a side column, when both fit. */
export const sideRightClass = `${twoColumns} min-[940px]:grid-cols-[minmax(0,1fr)_304px]`;

export const sideLeftClass = `${twoColumns} min-[940px]:grid-cols-[304px_minmax(0,1fr)]`;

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

/** A link in the settings menu. Set aria-current on the current one too. */
export function settingsLinkClass(current: boolean): string {
  return `min-h-12 rounded-full px-5 py-3 text-base leading-6 font-semibold ${
    current ? "bg-foreground text-inset" : "text-foreground hover:bg-surface"
  }`;
}

/** The card of one theme. The radio button inside is the real control. */
export const themeOptionClass =
  "flex min-w-0 cursor-pointer flex-col gap-3.5 rounded-[20px] border-3 border-border bg-surface p-3 hover:border-field has-checked:border-edge";

export const radioClass =
  "h-5.5 w-5.5 flex-none cursor-pointer appearance-none rounded-full border-2 border-field bg-inset checked:border-7 checked:border-edge";

/** The options of a post or a comment. */
export const optionsPanelClass = "w-42 rounded-[18px] border border-field bg-inset p-1.5";

/** The unread count on the bell. */
export const badgeClass =
  "h-5.5 min-w-5.5 rounded-full border-2 border-edge bg-accent px-1 text-center text-xs leading-4.5 font-bold text-on-accent shadow-[0_0_0_2px_var(--color-inset)]";

/** The notifications under the bell. */
export const trayClass = "overflow-hidden rounded-3xl border border-field bg-surface";

const option =
  "block min-h-11 w-full cursor-pointer rounded-xl px-3 py-2 text-left text-[15px] font-semibold";

export const optionClass = `${option} text-foreground hover:bg-raised focus:bg-raised`;

/** Danger text is hard to read on the raised color, so this one is filled. */
export const dangerOptionClass = `${option} text-danger hover:bg-danger hover:text-on-danger`;

export const menuPanelClass = "rounded-[20px] border border-field bg-surface p-2";

export const menuItemClass =
  "block w-full cursor-pointer rounded-xl px-3 py-2.5 text-left text-[15px] leading-6 font-semibold text-foreground hover:bg-raised aria-disabled:cursor-not-allowed aria-disabled:text-subtle";

/** The text of a page that only says one thing, such as "not found". */
export const statusTextClass = "max-w-130 text-[19px] leading-[30px] text-muted";

/** Around the button that loads more of a list, or an ErrorLine and that button. */
export function loadMoreRowClass(failed: boolean): string {
  return failed
    ? "flex flex-wrap items-center justify-between gap-3"
    : "flex justify-center";
}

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
