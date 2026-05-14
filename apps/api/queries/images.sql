-- name: CreateImage :one
INSERT INTO images (user_id, title, description, filename, original_name, file_path, file_size, content_type, is_public)
VALUES (@user_id, @title, @description, @filename, @original_name, @file_path, @file_size, @content_type, @is_public)
RETURNING id, user_id, title, description, filename, original_name, file_path, file_size, content_type, view_count, is_public, created_at;

-- name: GetImageByID :one
SELECT i.id, i.user_id, u.username, i.title, i.description, i.filename, i.original_name, i.file_path,
       i.file_size, i.content_type, i.view_count, i.is_public, i.created_at
FROM images i
JOIN users u ON i.user_id = u.id
WHERE i.id = @id;

-- name: ListImages :many
SELECT i.id, i.user_id, u.username, i.title, i.description, i.filename, i.original_name, i.file_path,
       i.file_size, i.content_type, i.view_count, i.is_public, i.created_at
FROM images i
JOIN users u ON i.user_id = u.id
WHERE i.is_public = true
  AND (@search = '' OR @search IS NULL OR i.title ILIKE '%' || @search || '%')
ORDER BY
  CASE WHEN @sortcol = 'created_at' THEN i.created_at ELSE NULL END DESC,
  CASE WHEN @sortcol = 'view_count' THEN i.view_count ELSE NULL END DESC,
  i.id DESC
LIMIT @row_limit OFFSET @row_offset;


-- name: CountImages :one
SELECT COUNT(*) as total
FROM images i
WHERE i.is_public = true
  AND (@search = '' OR @search IS NULL OR i.title ILIKE '%' || @search || '%');

-- name: IncrementViewCount :exec
UPDATE images SET view_count = view_count + 1 WHERE id = @id;

-- name: DeleteImageByID :exec
DELETE FROM images WHERE id = @id AND user_id = @user_id;

-- name: ImageExistsByID :one
SELECT EXISTS(SELECT 1 FROM images WHERE id = @id);

-- name: GetImageOwnershipByFilename :one
SELECT user_id, is_public FROM images WHERE filename = @filename;
