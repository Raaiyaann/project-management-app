package utils

import "github.com/gofiber/fiber/v3"

// membuat struct untuk template standar response
type Response struct {
	Status       string `json:"status"`
	ResponseCode int    `json:"response_code"`
	Message      string `json:"message,omitempty"`
	Data         any    `json:"data,omitempty"`
	Error        string `json:"error,omitempty"`
}

func Success(c fiber.Ctx, message string, data any) error {
	return c.Status(fiber.StatusOK).JSON(Response{
		Status:       "success",
		ResponseCode: fiber.StatusOK,
		Message:      message,
		Data:         data,
	})
}

// contoh response jika berhasil
// {
//     "status": "success",
//     "response_code": 200,
//     "message": "User retrieved successfully",
//     "data": {
//         "id": "uuid-user",
//         "name": "Rayyan"
//     }
// }

// ALASAN FAILURE ITU MENGGUNAKAN PARAMETER "statusCode" agar untuk response error yang lain itu tidak perlu dibuat fungsi lagi
// sehingga satu fungsi ini bisa digunakan untuk semua reponse gagal 
func Failure(c fiber.Ctx, statusCode int, message string, err string) error {
	return c.Status(statusCode).JSON(Response{
		Status:       "error",
		ResponseCode: statusCode,
		Message:      message,
		Error:        err,
	})
}

// contoh response jika gagal
// {
//     "status": "error",
//     "response_code": 404,
//     "message": "User not found",
//     "error": "user does not exist"
// }


