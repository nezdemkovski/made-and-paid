package models

func IdentityElements(column string) string {
	return "jsonb_array_elements(case jsonb_typeof(" + column + ") when 'array' then " + column + " else '[]'::jsonb end)"
}

func IdentityCodeLike(column string) string {
	return "exists (select 1 from " + IdentityElements(column) + " i where i->>'code' ilike ?)"
}

func IdentityCodeMatches(column string) string {
	return "exists (select 1 from " + IdentityElements(column) + " i where i->>'type' = ? and i->>'code' ~ ?)"
}
