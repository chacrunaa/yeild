package item

const insertItemQuery = `
	INSERT INTO example.item (id, name, status)
	VALUES ($1, $2, $3)
`

const getItemByIDQuery = `
	SELECT id, name, status, created_at, updated_at
	FROM example.item
	WHERE id = $1
`

// listItemsQuery selects a page with an optional status filter.
// $1 = status ('' → no filter), $2 = limit, $3 = offset.
const listItemsQuery = `
	SELECT id, name, status, created_at, updated_at
	FROM example.item
	WHERE ($1 = '' OR status = $1)
	ORDER BY created_at DESC
	LIMIT $2 OFFSET $3
`

const countItemsQuery = `
	SELECT count(*)
	FROM example.item
	WHERE ($1 = '' OR status = $1)
`
