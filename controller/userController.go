package controller

import (
	"fmt"
	"kelas-santai-go-gorm/database"
	"kelas-santai-go-gorm/entity"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

func CreateUser(c *fiber.Ctx) error {

	var data map[string]string
	if err := c.BodyParser(&data); err != nil {
		return c.Status(530).JSON(fiber.Map{
			"message" : "Failed",
			"error" : err.Error(),
		})
	}

	// create user
	// password akan di encrycpt
	password := data["password"]
	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)

	user := entity.People{
		Name: data["name"],
		Email: data["email"],
		Password: string(hashedPassword),
		Address: data["address"],
		HandPhone: data["handphone"],
		CodePos: data["codepos"],
	}

	database.DB.Create(&user)

    return c.JSON(fiber.Map{
        "message": "Create User",
    })
}

// membuat login dengan menggunakan jwt token

func LoginUsers(c *fiber.Ctx) error {
	var data map[string]string

	if err:= c.BodyParser(&data); err != nil {
		return c.Status(503).JSON(fiber.Map{
			"message" : "failed",
			"error" : err.Error(),
		})
	}

	email := data["email"]
	password := data["password"]

	var user entity.People

	database.DB.Where("email = ?", email).First(&user)

	if user.ID == 0 {
		return c.Status(503).JSON(fiber.Map {
			"message" : "Failed",
			"error" : "user not found",
		})
	}

	// cek password
	err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))

	if err != nil {
		return c.Status(503).JSON(fiber.Map{
			"message" : "Failed",
			"error" : "Invalid passowrd",
		})
	}



	// jika berhasil login akan menghasilkan jwt
	claim := jwt.MapClaims {
		"id" : user.ID,
		"name" : user.Name,
		"email" : user.Email,
		"role" : "user",
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claim)
	signedToken, err := token.SignedString([]byte("secret"))

	if err != nil {
		panic(err)
	} 

	return c.JSON(fiber.Map {
		"message" : "Login Success",
		"token" : signedToken,
	})

}


func GetUsers(c *fiber.Ctx) error {
	// jika terdapat param akan dikembalikan sesuai param ,
	// jika tidak ada akan dikembalikan semua
	
	id := c.Query("id")

	baseQuery := database.DB

	if id != "" {
		baseQuery = baseQuery.Where("id = ?", id)
	}

	var Datas []entity.People
	baseQuery.Find(&Datas)

	return c.JSON(fiber.Map{
		"message" : "Get All users",
		"data" : Datas,
	})
}


func UpdateUser(c *fiber.Ctx) error {
	
	// update user
	// menampung data si user
	var user entity.People
	var models entity.People

	// // query id
	id := c.Query("id")
	if id == "" {
		return c.Status(503).JSON(fiber.Map {
			"message" : "failed",
			"error": "id is required",
		})
	}

	// body parser
	if err := c.BodyParser(&models); err != nil {
		return c.Status(503).JSON(fiber.Map {
			"message" : "Failed",
			"error" : err.Error(),
		})
	}


	// cari data berdasarkan id
	database.DB.Where("id = ?", id).First(&user)

	user.Name = models.Name
	user.Email = models.Email
	user.Address = models.Address
	user.HandPhone = models.HandPhone
	user.CodePos = models.CodePos
	
	database.DB.Save(&user)
	
	return c.JSON(fiber.Map{
		"message" : "update user",
	})
}

func DeleteUser(c *fiber.Ctx) error {
	id := c.Query("id")

	if id == "" {
		return c.Status(503).JSON(fiber.Map {
			"message" : "failed",
			"error": "ID is required",
		})
	}

	var user entity.People
	database.DB.Where("id = ?", id).First(&user)
	database.DB.Delete(&user)

	return c.JSON(fiber.Map {
		"message" : "Delete User",
	})
}


func GetProfileFromToken(c *fiber.Ctx) error {
	id := c.Locals("id")
	name := c.Locals("name")
	email := c.Locals("email")
	role := c.Locals("role")

	fmt.Println("id : ", id)
	fmt.Println("name : ", name)
	fmt.Println("email : ", email)
	fmt.Println("role : ", role)

	var user entity.People
	database.DB.Where("id = ?", id).First(&user)

	return c.JSON(fiber.Map{
		"data" : user,
	})

	// return  c.JSON(fiber.Map {
	// 	"id" : id,
	// 	"name" : name,
	// 	"email" : email,
	// 	"role" : role,
	// })
}