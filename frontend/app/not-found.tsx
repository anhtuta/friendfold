import { StatusPage } from "@/components/StatusPage";
import { pageNotFoundBody, pageNotFoundHeading } from "@/lib/copy";

/** For unknown addresses. The one built into Next.js ignores the chosen theme. */
export default function NotFound() {
  return <StatusPage kind="missing" heading={pageNotFoundHeading} message={pageNotFoundBody} />;
}
