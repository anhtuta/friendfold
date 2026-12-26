/** The two-tone papers in app/globals.css, chosen with data-paper. */
export const papers = ["blue", "coral", "green", "violet", "orange", "teal", "pink"] as const;

export type Paper = (typeof papers)[number];

/**
 * The paper that colors a person's avatar and cover until they add photos. It
 * comes from their ID, so it is the same everywhere, for every viewer, and
 * after a name change. The ID stays a string: it is too long for a number.
 */
export function personPaper(userId: string): Paper {
  let index = 0;
  for (const digit of userId) {
    index = (index * 10 + digit.charCodeAt(0)) % papers.length;
  }
  return papers[index] ?? papers[0];
}
