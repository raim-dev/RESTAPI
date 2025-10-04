package routers

import (
	"api/src/controllers"
)

var usersRoutes = []Route{
	{
		URI:          "/users",
		Method:       "POST",
		Function:     controllers.Create,
		AuthRequired: false,
	},
	{
		URI:          "/users",
		Method:       "GET",
		Function:     controllers.GetAll,
		AuthRequired: false,
	},
	{
		URI:          "/users/{userId}",
		Method:       "GET",
		Function:     controllers.GetById,
		AuthRequired: false,
	},
	{
		URI:          "/users/{userId}",
		Method:       "PUT",
		Function:     controllers.Update,
		AuthRequired: false,
	},
	{
		URI:          "/users/{userId}",
		Method:       "DELETE",
		Function:     controllers.Delete,
		AuthRequired: false,
	},
}
