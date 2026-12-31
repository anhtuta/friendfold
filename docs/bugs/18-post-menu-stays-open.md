# BUG-18: The post menu stays open when you click elsewhere

**Status:** Open  
**Severity:** Medium  
**Module:** web  
**Reproduced:** No (found by code review)

## Problem

The options menu on your own post or comment stays open when you click or tap elsewhere on the page, or move past it with Tab. It keeps covering the content below it, and several menus can be open at once. It closes only with Escape, with its own button, or by choosing an action.

The account menu and the notification tray close in all of these cases.

## Cause

`PostMenu` in `frontend/components/PostMenu.tsx` has its own open and close code, which handles only Escape and its own buttons. It does not notice a click outside the menu or focus leaving it.

The account menu and the notification tray share this behavior through `useDropdown` in `frontend/lib/useDropdown.ts`. `PostMenu` does not use it.

## How to reproduce

Nobody has confirmed this in a browser yet. Expected steps:

1. Sign in and open the options menu on one of your posts.
2. Click an empty part of the page. The menu stays open.
3. Press Tab until focus leaves the menu. The menu stays open.
4. Open the menu on another of your posts. Both menus are open.

## Proposed fix

- Use `useDropdown` in `PostMenu` in place of its own state and Escape handler.
- Keep moving focus to the first action when the menu opens. `useDropdown` does not do this, and the other two menus do not need it.
- Keep Edit and Delete closing the menu without returning focus to its button, as they do now.

## Acceptance criteria

- [ ] A regression test fails before the fix and passes after it.
- [ ] The menu closes with a click elsewhere and when Tab or Shift+Tab leaves it, on both posts and comments.
- [ ] Opening one menu closes any other.
- [ ] Escape still closes the menu and returns focus to its button, and opening it still focuses the first action.
