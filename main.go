package main

import (
	"log"
	"net/http"

	"github.com/gofiber/fiber/v3"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type MongoInstance struct {
	Client *mongo.Client
	Db     *mongo.Database
}

var mg MongoInstance

const dbName = "fiber-hrms"
const mongoURL = "mongodb://localhost:27017"

type Employee struct {
	ID     bson.ObjectID `json:"id,omitempty" bson:"_id,omitempty"`
	Name   string        `json:"name" bson:"name"`
	Salary float64       `json:"salary" bson:"salary"`
	Age    float64       `json:"age" bson:"age"`
}

type EmployeeInsertUpdateDto struct {
	Name   string        `json:"name" bson:"name"`
	Salary float64       `json:"salary" bson:"salary"`
	Age    float64       `json:"age" bson:"age"`
}

func Connect() error {
	serverApi := options.ServerAPI(options.ServerAPIVersion1)

	opts := options.Client().ApplyURI(mongoURL).SetServerAPIOptions(serverApi)

	client, err := mongo.Connect(opts)

	if err != nil {
		return err
	}

	db := client.Database(dbName)

	mg = MongoInstance{
		Client: client,
		Db:     db,
	}
	return nil

}

func main() {
	if err := Connect(); err != nil {
		log.Fatal(err)
	}
	app := fiber.New()

	app.Get("/employee", func(c fiber.Ctx) error {

		var employees []Employee = make([]Employee, 0)
		query := bson.M{}
		cursor, err := mg.Db.Collection("employees").Find(c.Context(), query)
		if err != nil {
			return c.Status(http.StatusInternalServerError).SendString(err.Error())
		}

		err = cursor.All(c.Context(), &employees)
		if err != nil {
			return c.Status(http.StatusInternalServerError).SendString(err.Error())
		}

		return c.JSON(employees)

	})
	app.Post("/employee", func(c fiber.Ctx) error {
		collection := mg.Db.Collection("employees")

		var employee EmployeeInsertUpdateDto

		if err := c.Bind().Body(&employee); err != nil {
			return c.Status(http.StatusBadRequest).SendString(err.Error())
		}

		result, err := collection.InsertOne(c.Context(), employee)
		if err != nil {
			return c.Status(http.StatusInternalServerError).SendString(err.Error())
		}
		filter := bson.M{
			"_id": result.InsertedID,
		}

		var createdEmployee Employee
		if err = collection.FindOne(c.Context(), filter).Decode(&createdEmployee); err != nil {
			return c.Status(http.StatusInternalServerError).SendString(err.Error())
		}

		return c.Status(http.StatusCreated).JSON(createdEmployee)

	})
	app.Put("/employee/:id", func(c fiber.Ctx) error {
		id := c.Params("id")
		dbId, err := bson.ObjectIDFromHex(id)
		if err != nil {
			return c.Status(http.StatusBadRequest).SendString(err.Error())
		}

		filter := bson.M{
			"_id": dbId,
		}

		employee := new(EmployeeInsertUpdateDto)

		if err = c.Bind().Body(&employee); err != nil {
			return c.Status(http.StatusBadRequest).SendString(err.Error())
		}

		updateData := bson.M{}

		if employee.Name != "" {
			updateData["name"] = employee.Name
		}
		if employee.Age != 0.0 {
			updateData["age"] = employee.Age
		}
		if employee.Salary != 0.0 {
			updateData["salary"] = employee.Salary
		}

		if len(updateData) == 0 {
			return c.Status(http.StatusBadRequest).JSON(fiber.Map{
				"message": "nothing to update",
			})
		}

		update := bson.M{
			"$set": updateData,
		}

		_, err = mg.Db.Collection("employees").UpdateOne(c.Context(), filter, update)
		if err != nil {
			return c.Status(http.StatusInternalServerError).SendString(err.Error())
		}

		return c.Status(http.StatusOK).JSON(employee)
	})
	app.Delete("/employee/:id", func(c fiber.Ctx) error {
		id := c.Params("id")
		dbId, err := bson.ObjectIDFromHex(id)
		if err != nil {
			return c.Status(http.StatusBadRequest).SendString(err.Error())
		}

		filter := bson.M{
			"_id": dbId,
		}

		_, err = mg.Db.Collection("employee").DeleteOne(c.Context(), filter)
		if err != nil {
			return c.Status(http.StatusInternalServerError).SendString(err.Error())
		}

		return c.Status(http.StatusOK).SendString("employee deleted")
	})

	log.Println("Server started in port 3000")
	log.Fatal(app.Listen(":30000"))

}
