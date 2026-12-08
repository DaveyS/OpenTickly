import { WebApiError } from "../shared/api/web-client.ts";

/*
 * The backend answers a duplicate project name (unique key) with a bare
 * 400 "Bad Request". Show the dialog's own "name already exists" text for
 * that case instead of the bare status text.
 */
export function projectSaveErrorMessage(err: unknown, nameTakenMessage: string): string {
  if (!(err instanceof WebApiError)) return nameTakenMessage;
  if (err.status === 400 && err.userMessage === "Bad Request") return nameTakenMessage;
  return err.userMessage;
}
