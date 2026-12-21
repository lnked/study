import { request, type RunResult } from "./progress";
export type CodeFiles = { model: string; logic: string };
export type Document = CodeFiles & { revision: number; passed: boolean };
export type Project = CodeFiles & {
  main: string;
  example: string;
  output: string;
  steps: string[];
  title: string;
};
export type WorkResult = {
  document: Document;
  project?: Project;
  checks?: boolean[];
  result?: RunResult;
};
export async function work<T = WorkResult>(
  email: string,
  action: string,
  fields: object = {},
  signal = new AbortController().signal,
): Promise<T> {
  const response = await request("student/workspace", signal, { ...fields, email, action });
  return response.json();
}
