const API_URL = process.env.EXPO_PUBLIC_XM_URL || "http://localhost:3000";

export async function subgoalGenerator(
  goal: string,
  Description: string
): Promise<any | undefined> {
  const goalTitle = goal;
  const goalDescription = Description;
  if (!goalTitle || !goalDescription) {
    throw new Error("Goal title and description are required");
  }

  const prompt = `You are a helpful assistant that breaks large goals into smaller, actionable subgoals.
Given the following goal and its description, return a numbered list of 2-7 short and clear subgoals that could help someone accomplish it.
Goal: ${goalTitle},
Description: ${goalDescription},
You will do this by following strictly this JSON format and only JSON so it is parsable by JSON.parse:

[
  {
    "Subgoal": "exampleTitle1",
    "Description": "exampleDescription1"
  },
  {
    "Subgoal": "exampleTitle2",
    "Description": "exampleDescription2"
  }
]

Return ONLY the raw JSON array. No prose, no markdown, no code fences.`;

  let res: Response;
  try {
    res = await fetch(`${API_URL}/llm/generate`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ prompt }),
    });
  } catch (e: any) {
    console.error("Network error contacting llm-service:", e);
    throw new Error("Cannot reach LLM service at " + API_URL + ". Is the gateway running?");
  }

  const bodyText = await res.text();
  let body: any;
  try {
    body = JSON.parse(bodyText);
  } catch {
    body = { error: bodyText };
  }

  if (!res.ok) {
    console.error("LLM service error:", res.status, body);
    throw new Error(
      "LLM service error " + res.status + ": " + (body?.error ?? bodyText) +
      (body?.hint ? "\nHint: " + body.hint : "")
    );
  }

  const raw: string = body?.response ?? "";
  if (!raw) {
    throw new Error("LLM returned an empty response.");
  }

  // Strip ```json ... ``` fences if the model included them
  const cleaned = raw
    .replace(/```(?:json|JSON)?\s*/g, "")
    .replace(/```\s*$/g, "")
    .trim();

  // Try to extract a JSON array even if the model added prose around it
  const arrayMatch = cleaned.match(/\[[\s\S]*\]/);
  const jsonStr = arrayMatch ? arrayMatch[0] : cleaned;

  try {
    return JSON.parse(jsonStr);
  } catch (e: any) {
    console.error("Failed to parse LLM JSON:", e, "Raw:", raw);
    throw new Error("LLM returned non-JSON content. Try again or use a stronger model.");
  }
}
