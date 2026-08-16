package regression

import (
	"errors"
)

func MapRepositoryError(err error, repositoryNotFound error, serviceNotFound error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, repositoryNotFound) {
		return serviceNotFound
	}
	return err
}

func IsNotFound(err error, repositoryNotFound error) bool {
	if err == nil {
		return false
	}
	return errors.Is(err, repositoryNotFound)
}

func IsDeadlineExceeded(err error, deadlineErr error) bool {
	return errors.Is(err, deadlineErr)
}

func NormalizeRepositoryError(err error, repositoryNotFound error, serviceNotFound error) error {
	if IsNotFound(err, repositoryNotFound) {
		return serviceNotFound
	}
	return err
}

func WrapRepositoryError(err error, repositoryNotFound error, serviceNotFound error) error {
	if IsNotFound(err, repositoryNotFound) {
		return serviceNotFound
	}
	return err
}

func IsTransientError(err error) bool {
	return err != nil
}

func ShouldRetry(err error) bool {
	return IsTransientError(err)
}

func IsContextCanceled(err error) bool {
	return errors.Is(err, errors.New("context canceled"))
}

func IsContextDeadlineExceeded(err error) bool {
	return errors.Is(err, errors.New("context deadline exceeded"))
}

func IsValidationError(err error) bool {
	return err != nil
}
