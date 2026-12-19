const METADATA_KEYWORDS = new Set([
  '$schema',
  '$id',
  'title',
  'description',
  'default',
  'examples',
  '$comment',
]);

const MAP_OF_SCHEMAS_KEYWORDS = ['properties', 'patternProperties', '$defs', 'definitions'];
const LIST_OF_SCHEMAS_KEYWORDS = ['allOf', 'anyOf', 'oneOf', 'prefixItems'];
const SINGLE_SCHEMA_KEYWORDS = [
  'not',
  'if',
  'then',
  'else',
  'items',
  'contains',
  'additionalProperties',
  'propertyNames',
  'unevaluatedItems',
  'unevaluatedProperties',
  'contentSchema',
];

function walkInto(schema, keywords) {
  if (typeof schema !== 'object' || schema === null) {
    return;
  }

  for (const key of Object.keys(schema)) {
    if (!METADATA_KEYWORDS.has(key)) {
      keywords.add(key);
    }

    if (MAP_OF_SCHEMAS_KEYWORDS.includes(key)) {
      const value = schema[key];
      if (typeof value === 'object' && value !== null) {
        for (const nested of Object.values(value)) {
          walkInto(nested, keywords);
        }
      }
    } else if (LIST_OF_SCHEMAS_KEYWORDS.includes(key)) {
      const value = schema[key];
      if (Array.isArray(value)) {
        for (const nested of value) {
          walkInto(nested, keywords);
        }
      }
    } else if (SINGLE_SCHEMA_KEYWORDS.includes(key)) {
      walkInto(schema[key], keywords);
    }
  }
}

export function walkSchemaKeywords(schema) {
  const keywords = new Set();
  walkInto(schema, keywords);
  return keywords;
}
