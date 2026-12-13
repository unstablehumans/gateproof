import { Validator } from "@cfworker/json-schema";
import type { components } from "./schema";
import { schemas } from "./validation.json";

export type Wire = components["schemas"];
const validators = new Map<string, Validator>();

export function matches<K extends keyof Wire>(
  schema: K,
  value: unknown,
): value is Wire[K] {
  let validator = validators.get(schema);
  if (!validator) {
    validator = new Validator(
      { $defs: schemas, $ref: `#/$defs/${schema}` },
      "2020-12",
    );
    validators.set(schema, validator);
  }
  return validator.validate(value).valid;
}
