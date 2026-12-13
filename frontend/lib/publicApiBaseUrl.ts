const defaultPublicAPIBaseURL = "http://localhost:8080";
const maxPublicAPIBaseURLLength = 200;

// Next.js puts the value into browser code only where the source says
// process.env.NEXT_PUBLIC_API_BASE_URL literally. Do not read it through a
// variable or parameter: the browser would silently use the default.
export function publicApiBaseUrl(
  value: string | undefined = process.env.NEXT_PUBLIC_API_BASE_URL,
): string {
  const raw = value?.trim();
  if (raw === undefined || raw === "") {
    return defaultPublicAPIBaseURL;
  }
  if (raw.length > maxPublicAPIBaseURLLength) {
    throw new Error("NEXT_PUBLIC_API_BASE_URL exceeds max length");
  }

  let parsed: URL;
  try {
    parsed = new URL(raw);
  } catch {
    throw new Error("NEXT_PUBLIC_API_BASE_URL must be an absolute http(s) URL");
  }
  if (parsed.protocol !== "http:" && parsed.protocol !== "https:") {
    throw new Error("NEXT_PUBLIC_API_BASE_URL must be an absolute http(s) URL");
  }
  return parsed.origin;
}
