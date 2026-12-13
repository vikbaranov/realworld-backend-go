package services

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"net/mail"
	"net/url"
	"time"

	. "github.com/go-jet/jet/v2/postgres"
	"github.com/go-jet/jet/v2/qrm"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/marcusmonteirodesouza/realworld-backend-go-jet-postgresql/.gen/realworld/public/model"
	. "github.com/marcusmonteirodesouza/realworld-backend-go-jet-postgresql/.gen/realworld/public/table"
)

type UsersService struct {
	db     *sql.DB
	jwt    *UsersServiceJWT
	logger *slog.Logger
}

type UsersServiceJWT struct {
	iss             string
	key             []byte
	parser          jwt.Parser
	signinMethod    jwt.SigningMethod
	validForSeconds int
}

func NewUsersService(db *sql.DB, jwt *UsersServiceJWT, logger *slog.Logger) UsersService {
	return UsersService{
		db:     db,
		jwt:    jwt,
		logger: logger,
	}
}

func NewUsersServiceJWT(iss string, key []byte, validForSeconds int) UsersServiceJWT {
	return UsersServiceJWT{
		iss:             iss,
		key:             key,
		parser:          *jwt.NewParser(jwt.WithValidMethods([]string{"HS256"}), jwt.WithExpirationRequired(), jwt.WithIssuedAt(), jwt.WithIssuer(iss)),
		signinMethod:    jwt.SigningMethodHS256,
		validForSeconds: validForSeconds,
	}
}

type RegisterUser struct {
	Email    string
	Username string
	Password string
}

func NewRegisterUser(email string, username string, password string) RegisterUser {
	return RegisterUser{
		Email:    email,
		Username: username,
		Password: password,
	}
}

type ListUsers struct {
	UserIDs *[]uuid.UUID
}

type UpdateUser struct {
	Email    Optional[string]
	Username Optional[string]
	Password Optional[string]
	Bio      Optional[string]
	Image    Optional[string]
}

func (usersService *UsersService) RegisterUser(ctx context.Context, registerUser RegisterUser) (*model.Users, error) {
	usersService.logger.InfoContext(ctx, "Registering user", "email", registerUser.Email, "username", registerUser.Username)

	if registerUser.Username == "" {
		return nil, blank("username")
	}

	if err := ValidateEmailFormat(registerUser.Email); err != nil {
		return nil, err
	}

	if registerUser.Password == "" {
		return nil, blank("password")
	}

	err := usersService.validateEmail(ctx, registerUser.Email)
	if err != nil {
		return nil, err
	}

	if err = usersService.validateUsername(ctx, registerUser.Username); err != nil {
		return nil, err
	}

	passwordHash, err := usersService.hashPassword(ctx, registerUser.Password)
	if err != nil {
		return nil, err
	}

	user := model.Users{
		Email:        registerUser.Email,
		Username:     registerUser.Username,
		PasswordHash: *passwordHash,
	}

	insertStmt := Users.INSERT(Users.Email, Users.Username, Users.PasswordHash).MODEL(user).RETURNING(Users.AllColumns)

	if err = insertStmt.QueryContext(ctx, usersService.db, &user); err != nil {
		return nil, err
	}

	usersService.logger.InfoContext(ctx, "User created", "userId", user.ID)

	return &user, nil
}

func (usersService *UsersService) GetUserById(ctx context.Context, userId uuid.UUID) (*model.Users, error) {
	user := model.Users{}

	selectStmt := SELECT(Users.AllColumns).FROM(Users).WHERE(Users.ID.EQ(UUID(userId)))

	err := selectStmt.QueryContext(ctx, usersService.db, &user)
	if err != nil {
		if errors.Is(err, qrm.ErrNoRows) {
			return nil, &NotFoundError{Resource: "user"}
		}
		return nil, err
	}

	return &user, nil
}

func (usersService *UsersService) GetUserByEmail(ctx context.Context, email string) (*model.Users, error) {
	user := model.Users{}

	selectStmt := SELECT(Users.AllColumns).FROM(Users).WHERE(Users.Email.EQ(String(email)))

	err := selectStmt.QueryContext(ctx, usersService.db, &user)
	if err != nil {
		if errors.Is(err, qrm.ErrNoRows) {
			return nil, &NotFoundError{Resource: "user"}
		}
		return nil, err
	}

	return &user, nil
}

func (usersService *UsersService) GetUserByUsername(ctx context.Context, username string) (*model.Users, error) {
	user := model.Users{}

	selectStmt := SELECT(Users.AllColumns).FROM(Users).WHERE(Users.Username.EQ(String(username)))

	err := selectStmt.QueryContext(ctx, usersService.db, &user)
	if err != nil {
		if errors.Is(err, qrm.ErrNoRows) {
			return nil, &NotFoundError{Resource: "profile"}
		}
		return nil, err
	}

	return &user, nil
}

func (usersService *UsersService) GetUserByToken(ctx context.Context, token string) (*model.Users, error) {
	jwt, err := usersService.jwt.parser.Parse(token, func(t *jwt.Token) (interface{}, error) { return usersService.jwt.key, nil })
	if err != nil {
		return nil, err
	}

	userIdString, err := jwt.Claims.GetSubject()
	if err != nil {
		return nil, err
	}

	userId, err := uuid.Parse(userIdString)
	if err != nil {
		return nil, err
	}

	user, err := usersService.GetUserById(ctx, userId)
	if err != nil {
		return nil, err
	}

	return user, nil
}

func (usersService *UsersService) ListUsers(ctx context.Context, listUsers ListUsers) (*[]model.Users, error) {
	condition := Bool(true)

	if listUsers.UserIDs != nil {
		if len(*listUsers.UserIDs) > 0 {
			var sqlUserIds []Expression

			for _, userId := range *listUsers.UserIDs {
				sqlUserIds = append(sqlUserIds, UUID(userId))
			}

			condition = condition.AND(Users.ID.IN(sqlUserIds...))
		} else {
			condition = condition.AND(Bool(false))
		}
	}

	var users []model.Users

	listUsersStmt := SELECT(Users.AllColumns).FROM(Users).WHERE(condition)

	err := listUsersStmt.QueryContext(ctx, usersService.db, &users)
	if err != nil {
		return nil, err
	}

	return &users, nil
}

func (usersService *UsersService) UpdateUser(ctx context.Context, userId uuid.UUID, updateUser UpdateUser) (*model.Users, error) {
	usersService.logger.InfoContext(ctx, "Updating user", "userId", userId, "email", updateUser.Email.Value, "username", updateUser.Username.Value, "isUpdatingPassword", updateUser.Password.Set)

	user, err := usersService.GetUserById(ctx, userId)
	if err != nil {
		return nil, err
	}

	if updateUser.Email.Set {
		if updateUser.Email.Null {
			return nil, blank("email")
		}
		if err = ValidateEmailFormat(updateUser.Email.Value); err != nil {
			return nil, err
		}
		if updateUser.Email.Value != user.Email {
			if err = usersService.validateEmail(ctx, updateUser.Email.Value); err != nil {
				return nil, err
			}
			user.Email = updateUser.Email.Value
		}
	}

	if updateUser.Username.Set {
		if updateUser.Username.Null || updateUser.Username.Value == "" {
			return nil, blank("username")
		}
		if updateUser.Username.Value != user.Username {
			if err = usersService.validateUsername(ctx, updateUser.Username.Value); err != nil {
				return nil, err
			}
			user.Username = updateUser.Username.Value
		}
	}

	if updateUser.Password.Set {
		if updateUser.Password.Null || updateUser.Password.Value == "" {
			return nil, blank("password")
		}
		passwordHash, err := usersService.hashPassword(ctx, updateUser.Password.Value)
		if err != nil {
			return nil, err
		}
		user.PasswordHash = *passwordHash
	}

	if updateUser.Bio.Set {
		user.Bio = nullIfEmpty(updateUser.Bio)
	}

	if updateUser.Image.Set {
		user.Image = nullIfEmpty(updateUser.Image)
		if user.Image != nil {
			if err = usersService.validateImage(*user.Image); err != nil {
				return nil, err
			}
		}
	}

	now := time.Now().UTC()

	user.UpdatedAt = &now

	updateStmt := Users.UPDATE(Users.Email, Users.Username, Users.PasswordHash, Users.Bio, Users.Image, Users.UpdatedAt).MODEL(user).WHERE(Users.ID.EQ(UUID(user.ID))).RETURNING(Users.AllColumns)

	if err = updateStmt.QueryContext(ctx, usersService.db, user); err != nil {
		return nil, err
	}

	return user, nil
}

func (usersService *UsersService) CheckPassword(ctx context.Context, userId uuid.UUID, password string) (*bool, error) {
	var dest struct {
		IsCorrectPassword bool
	}

	checkPasswordStmt := SELECT(Users.PasswordHash.EQ(StringExp(Func("crypt", String(password), Users.PasswordHash))).AS("is_correct_password")).FROM(Users).WHERE(Users.ID.EQ(UUID(userId)))

	err := checkPasswordStmt.QueryContext(ctx, usersService.db, &dest)
	if err != nil {
		if errors.Is(err, qrm.ErrNoRows) {
			return nil, &NotFoundError{Resource: "user"}
		}
		return nil, err
	}

	return &dest.IsCorrectPassword, nil
}

func (usersService *UsersService) GetToken(ctx context.Context, user *model.Users) (*string, error) {
	now := time.Now()

	exp := now.Add(time.Second * time.Duration(usersService.jwt.validForSeconds))

	token := jwt.NewWithClaims(usersService.jwt.signinMethod, jwt.MapClaims{
		"exp": exp.Unix(),
		"iat": now.Unix(),
		"iss": usersService.jwt.iss,
		"sub": user.ID,
	})

	jwt, err := token.SignedString(usersService.jwt.key)

	if err != nil {
		return nil, err
	}

	return &jwt, nil
}

func (usersService *UsersService) hashPassword(ctx context.Context, password string) (*string, error) {
	const minPasswordLength, maxPasswordLength = 8, 72

	if len(password) < minPasswordLength {
		return nil, &InvalidArgumentError{Field: "password", Reason: fmt.Sprintf("is too short (minimum is %d characters)", minPasswordLength)}
	}

	if len(password) > maxPasswordLength {
		return nil, &InvalidArgumentError{Field: "password", Reason: fmt.Sprintf("is too long (maximum is %d characters)", maxPasswordLength)}
	}

	var dest struct {
		PasswordHash string
	}

	hashPasswordStmt := SELECT(StringExp(Func("crypt", String(password), Func("gen_salt", String("bf")))).AS("password_hash"))

	err := hashPasswordStmt.QueryContext(ctx, usersService.db, &dest)
	if err != nil {
		return nil, err
	}

	return &dest.PasswordHash, nil
}

// ValidateEmailFormat accepts a bare address only, not "Name <address>".
func ValidateEmailFormat(email string) error {
	if email == "" {
		return blank("email")
	}

	addr, err := mail.ParseAddress(email)
	if err != nil || addr.Address != email {
		return &InvalidArgumentError{Field: "email", Reason: "is invalid"}
	}

	return nil
}

func (usersService *UsersService) validateEmail(ctx context.Context, email string) error {
	var emailExistsDest struct {
		EmailExists bool
	}

	emailExistsStmt := SELECT(EXISTS(Users.SELECT(Users.ID).WHERE(Users.Email.EQ(String(email)))).AS("email_exists"))

	if err := emailExistsStmt.QueryContext(ctx, usersService.db, &emailExistsDest); err != nil {
		return err
	}

	if emailExistsDest.EmailExists {
		return &AlreadyExistsError{Field: "email"}
	}

	return nil
}

func (usersService *UsersService) validateUsername(ctx context.Context, username string) error {
	var usernameExistsDest struct {
		UsernameExists bool
	}

	usernameExistsStmt := SELECT(EXISTS(Users.SELECT(Users.ID).WHERE(Users.Username.EQ(String(username)))).AS("username_exists"))

	err := usernameExistsStmt.QueryContext(ctx, usersService.db, &usernameExistsDest)
	if err != nil {
		return err
	}

	if usernameExistsDest.UsernameExists {
		return &AlreadyExistsError{Field: "username"}
	}

	return nil
}

func (usersService *UsersService) validateImage(image string) error {
	_, err := url.ParseRequestURI(image)
	if err != nil {
		return &InvalidArgumentError{Field: "image", Reason: "is invalid"}
	}

	return nil
}

func nullIfEmpty(o Optional[string]) *string {
	if o.Null || o.Value == "" {
		return nil
	}
	return &o.Value
}
