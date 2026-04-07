package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"cloudflare-caching-purge/backend/internal/model"
	"golang.org/x/crypto/bcrypt"
)

var ErrUserNotFound = errors.New("用户不存在")

type UserRepository interface {
	EnsureAdmin(ctx context.Context, username, password string) error
	GetByUsername(ctx context.Context, username string) (model.User, error)
	List(ctx context.Context) ([]model.User, error)
	Save(ctx context.Context, user model.User) (model.User, error)
	Delete(ctx context.Context, id int64) error
	CountByRole(ctx context.Context, role string) (int, error)
}

type SQLiteUserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *SQLiteUserRepository {
	return &SQLiteUserRepository{db: db}
}

func (r *SQLiteUserRepository) EnsureAdmin(ctx context.Context, username, password string) error {
	username = strings.TrimSpace(username)
	if username == "" {
		return errors.New("管理员用户名不能为空")
	}
	hashedPassword, err := hashPassword(password)
	if err != nil {
		return fmt.Errorf("加密管理员密码失败: %w", err)
	}
	if _, err := r.db.ExecContext(ctx, `
INSERT INTO users (username, password, role, lark_user_id, updated_at)
VALUES (?, ?, ?, '', CURRENT_TIMESTAMP)
ON CONFLICT(username) DO UPDATE SET
  password = excluded.password,
  role = excluded.role,
  updated_at = CURRENT_TIMESTAMP
`, username, hashedPassword, model.RoleAdmin); err != nil {
		return fmt.Errorf("初始化管理员账号失败: %w", err)
	}
	return nil
}

func (r *SQLiteUserRepository) GetByUsername(ctx context.Context, username string) (model.User, error) {
	row := r.db.QueryRowContext(ctx, `
SELECT id, username, password, role, lark_user_id
FROM users
WHERE username = ?
`, strings.TrimSpace(username))
	return scanUser(row)
}

func (r *SQLiteUserRepository) List(ctx context.Context) ([]model.User, error) {
	rows, err := r.db.QueryContext(ctx, `
SELECT id, username, password, role, lark_user_id
FROM users
ORDER BY
  CASE role WHEN 'admin' THEN 0 ELSE 1 END,
  username ASC
`)
	if err != nil {
		return nil, fmt.Errorf("查询用户列表失败: %w", err)
	}
	defer rows.Close()

	var users []model.User
	for rows.Next() {
		var user model.User
		if err := rows.Scan(&user.ID, &user.Username, &user.Password, &user.Role, &user.LarkUserID); err != nil {
			return nil, fmt.Errorf("读取用户列表失败: %w", err)
		}
		users = append(users, sanitizeUser(user))
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("遍历用户列表失败: %w", err)
	}
	return users, nil
}

func (r *SQLiteUserRepository) Save(ctx context.Context, user model.User) (model.User, error) {
	user.Username = strings.TrimSpace(user.Username)
	user.Role = strings.TrimSpace(user.Role)
	user.LarkUserID = strings.TrimSpace(user.LarkUserID)
	if user.Username == "" {
		return model.User{}, errors.New("用户名不能为空")
	}
	if user.Role != model.RoleAdmin && user.Role != model.RoleUser {
		return model.User{}, errors.New("角色必须为 admin 或 user")
	}

	if user.ID == 0 {
		if strings.TrimSpace(user.Password) == "" {
			return model.User{}, errors.New("新建用户必须填写密码")
		}
		hashedPassword, err := hashPassword(user.Password)
		if err != nil {
			return model.User{}, fmt.Errorf("加密用户密码失败: %w", err)
		}
		result, err := r.db.ExecContext(ctx, `
INSERT INTO users (username, password, role, lark_user_id, updated_at)
VALUES (?, ?, ?, ?, CURRENT_TIMESTAMP)
`, user.Username, hashedPassword, user.Role, user.LarkUserID)
		if err != nil {
			return model.User{}, fmt.Errorf("创建用户失败: %w", err)
		}
		id, err := result.LastInsertId()
		if err != nil {
			return model.User{}, fmt.Errorf("读取用户 ID 失败: %w", err)
		}
		user.ID = id
		return sanitizeUser(user), nil
	}

	var err error
	if strings.TrimSpace(user.Password) == "" {
		_, err = r.db.ExecContext(ctx, `
UPDATE users
SET username = ?, role = ?, lark_user_id = ?, updated_at = CURRENT_TIMESTAMP
WHERE id = ?
`, user.Username, user.Role, user.LarkUserID, user.ID)
	} else {
		hashedPassword, hashErr := hashPassword(user.Password)
		if hashErr != nil {
			return model.User{}, fmt.Errorf("加密用户密码失败: %w", hashErr)
		}
		_, err = r.db.ExecContext(ctx, `
UPDATE users
SET username = ?, password = ?, role = ?, lark_user_id = ?, updated_at = CURRENT_TIMESTAMP
WHERE id = ?
`, user.Username, hashedPassword, user.Role, user.LarkUserID, user.ID)
	}
	if err != nil {
		return model.User{}, fmt.Errorf("更新用户失败: %w", err)
	}

	saved, err := r.getByID(ctx, user.ID)
	if err != nil {
		return model.User{}, err
	}
	return sanitizeUser(saved), nil
}

func (r *SQLiteUserRepository) Delete(ctx context.Context, id int64) error {
	result, err := r.db.ExecContext(ctx, "DELETE FROM users WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("删除用户失败: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("读取用户删除结果失败: %w", err)
	}
	if affected == 0 {
		return ErrUserNotFound
	}
	return nil
}

func (r *SQLiteUserRepository) CountByRole(ctx context.Context, role string) (int, error) {
	row := r.db.QueryRowContext(ctx, "SELECT COUNT(1) FROM users WHERE role = ?", role)
	var total int
	if err := row.Scan(&total); err != nil {
		return 0, fmt.Errorf("统计角色数量失败: %w", err)
	}
	return total, nil
}

func (r *SQLiteUserRepository) getByID(ctx context.Context, id int64) (model.User, error) {
	row := r.db.QueryRowContext(ctx, `
SELECT id, username, password, role, lark_user_id
FROM users
WHERE id = ?
`, id)
	return scanUser(row)
}

func scanUser(row *sql.Row) (model.User, error) {
	var user model.User
	if err := row.Scan(&user.ID, &user.Username, &user.Password, &user.Role, &user.LarkUserID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return model.User{}, ErrUserNotFound
		}
		return model.User{}, fmt.Errorf("查询用户失败: %w", err)
	}
	return user, nil
}

func sanitizeUser(user model.User) model.User {
	user.Password = ""
	return user
}

func hashPassword(password string) (string, error) {
	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hashed), nil
}

func CheckPassword(user model.User, password string) bool {
	return bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)) == nil
}
