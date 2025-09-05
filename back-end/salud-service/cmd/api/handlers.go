package main

import (
	"context"
	"html/template"
	"net/http"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// 📌 Lista de usuarios
func getUsers(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	cursor, err := usersCollection.Find(ctx, bson.M{})
	if err != nil {
		http.Error(w, "Error al listar usuarios: "+err.Error(), http.StatusInternalServerError)
		return
	}
	defer cursor.Close(ctx)

	var users []User
	if err := cursor.All(ctx, &users); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	tmpl := `
	<!DOCTYPE html>
	<html>
	<head><title>Lista de Usuarios</title></head>
	<body>
		<h1>Lista de Usuarios</h1>
		<table>
			<tr><th>ID</th><th>Nombre</th><th>Correo</th><th>Acciones</th></tr>
			{{range .}}
			<tr>
				<td>{{.ID.Hex}}</td>
				<td>{{.Name}}</td>
				<td>{{.Email}}</td>
				<td>
					<a href="/user/update?id={{.ID.Hex}}">Actualizar</a>
					<a href="/user/delete?id={{.ID.Hex}}">Eliminar</a>
					<a href="/user/health?id={{.ID.Hex}}">Salud</a>
				</td>
			</tr>
			{{end}}
		</table>
		<a href="/user/create">Crear Usuario</a>
	</body>
	</html>`

	t, _ := template.New("users").Parse(tmpl)
	t.Execute(w, users)
}

// 📌 Crear usuario
func createUser(w http.ResponseWriter, r *http.Request) {
	if r.Method == "POST" {
		name := r.FormValue("name")
		email := r.FormValue("email")

		user := User{Name: name, Email: email}

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		res, err := usersCollection.InsertOne(ctx, user)
		if err != nil {
			http.Error(w, "Error insertando usuario: "+err.Error(), http.StatusInternalServerError)
			return
		}

		user.ID = res.InsertedID.(primitive.ObjectID)
		http.Redirect(w, r, "/users", http.StatusSeeOther)
		return
	}

	tmpl := `
	<!DOCTYPE html>
	<html>
	<head><title>Crear Usuario</title></head>
	<body>
		<h1>Crear Usuario</h1>
		<form action="/user/create" method="POST">
			<label>Nombre:</label><input type="text" name="name" required><br>
			<label>Email:</label><input type="email" name="email" required><br>
			<input type="submit" value="Crear">
		</form>
	</body>
	</html>`

	t, _ := template.New("form").Parse(tmpl)
	t.Execute(w, nil)
}

// 📌 Actualizar usuario
func updateUser(w http.ResponseWriter, r *http.Request) {
	userID := r.URL.Query().Get("id")
	objID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		http.Error(w, "ID inválido", http.StatusBadRequest)
		return
	}

	if r.Method == "POST" {
		name := r.FormValue("name")
		email := r.FormValue("email")

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		_, err := usersCollection.UpdateOne(ctx, bson.M{"_id": objID}, bson.M{"$set": bson.M{"name": name, "email": email}})
		if err != nil {
			http.Error(w, "Error actualizando usuario: "+err.Error(), http.StatusInternalServerError)
			return
		}

		http.Redirect(w, r, "/users", http.StatusSeeOther)
		return
	}

	// Obtener usuario actual
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var u User
	err = usersCollection.FindOne(ctx, bson.M{"_id": objID}).Decode(&u)
	if err != nil {
		http.Error(w, "Usuario no encontrado", http.StatusNotFound)
		return
	}

	tmpl := `
	<!DOCTYPE html>
	<html>
	<head><title>Actualizar Usuario</title></head>
	<body>
		<h1>Actualizar Usuario</h1>
		<form action="/user/update?id={{.ID.Hex}}" method="POST">
			<input type="text" name="name" value="{{.Name}}" required><br>
			<input type="email" name="email" value="{{.Email}}" required><br>
			<input type="submit" value="Actualizar">
		</form>
	</body>
	</html>`

	t, _ := template.New("form").Parse(tmpl)
	t.Execute(w, u)
}

// 📌 Eliminar usuario
func deleteUser(w http.ResponseWriter, r *http.Request) {
	userID := r.URL.Query().Get("id")
	objID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		http.Error(w, "ID inválido", http.StatusBadRequest)
		return
	}

	if r.Method == "POST" {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		_, err := usersCollection.DeleteOne(ctx, bson.M{"_id": objID})
		if err != nil {
			http.Error(w, "Error eliminando usuario: "+err.Error(), http.StatusInternalServerError)
			return
		}

		http.Redirect(w, r, "/users", http.StatusSeeOther)
		return
	}

	// Obtener usuario actual
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var u User
	err = usersCollection.FindOne(ctx, bson.M{"_id": objID}).Decode(&u)
	if err != nil {
		http.Error(w, "Usuario no encontrado", http.StatusNotFound)
		return
	}

	tmpl := `
	<!DOCTYPE html>
	<html>
	<head><title>Eliminar Usuario</title></head>
	<body>
		<h1>Eliminar Usuario</h1>
		<p>¿Eliminar al usuario {{.Name}}?</p>
		<form action="/user/delete?id={{.ID.Hex}}" method="POST">
			<input type="submit" value="Eliminar">
		</form>
		<a href="/users">Cancelar</a>
	</body>
	</html>`

	t, _ := template.New("confirm").Parse(tmpl)
	t.Execute(w, u)
}


// updateUserHealth muestra y actualiza la clasificación de salud del usuario
func updateUserHealth(w http.ResponseWriter, r *http.Request) {
	userID := r.URL.Query().Get("id")
	objID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		http.Error(w, "ID inválido", http.StatusBadRequest)
		return
	}

	// Si es POST → guardar cambios y mostrar confirmación
	if r.Method == "POST" {
		clasificacion := r.FormValue("clasificacion")
		regimen := r.FormValue("regimen")

		// Validación: si respondió "si", el régimen es obligatorio
		if clasificacion == "si" && regimen == "" {
			http.Error(w, "Debe seleccionar un régimen si está afiliado", http.StatusBadRequest)
			return
		}

		// Si no está afiliado o no refiere → limpiar régimen
		if clasificacion != "si" {
			regimen = ""
		}

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		_, err := usersCollection.UpdateOne(
			ctx,
			bson.M{"_id": objID},
			bson.M{"$set": bson.M{"clasificacion": clasificacion, "regimen": regimen}},
		)
		if err != nil {
			http.Error(w, "Error actualizando salud: "+err.Error(), http.StatusInternalServerError)
			return
		}

		// Obtener usuario actualizado
		var u User
		err = usersCollection.FindOne(ctx, bson.M{"_id": objID}).Decode(&u)
		if err != nil {
			http.Error(w, "Usuario no encontrado tras actualización", http.StatusNotFound)
			return
		}

		// Página de confirmación
		tmpl := `
		<!DOCTYPE html>
		<html>
		<head><title>Confirmación Salud</title></head>
		<body>
			<h1>Clasificación de Salud guardada</h1>
			<p><strong>Nombre:</strong> {{.Name}}</p>
			<p><strong>Clasificación:</strong> {{.Clasificacion}}</p>
			{{if eq .Clasificacion "si"}}
			<p><strong>Régimen:</strong> {{.Regimen}}</p>
			{{end}}
			<br>
			<a href="/user/health?id={{.ID.Hex}}"><button>Actualizar</button></a>
			<a href="/users"><button>Volver a Usuarios</button></a>
		</body>
		</html>`

		t, _ := template.New("confirm").Parse(tmpl)
		t.Execute(w, u)
		return
	}

	// Si es GET → mostrar formulario normal
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var u User
	err = usersCollection.FindOne(ctx, bson.M{"_id": objID}).Decode(&u)
	if err != nil {
		http.Error(w, "Usuario no encontrado", http.StatusNotFound)
		return
	}

	// Formulario HTML
	tmpl := `
	<!DOCTYPE html>
	<html>
	<head><title>Clasificación Salud</title></head>
	<body>
		<h1>Clasificación de Salud - {{.Name}}</h1>
		<form action="/user/health?id={{.ID.Hex}}" method="POST">
			<label>¿Está afiliado a una entidad de seguridad social en salud?</label><br>
			<select name="clasificacion" required onchange="toggleRegimen(this.value)">
				<option value="si" {{if eq .Clasificacion "si"}}selected{{end}}>Sí</option>
				<option value="no" {{if eq .Clasificacion "no"}}selected{{end}}>No</option>
				<option value="no refiere" {{if eq .Clasificacion "no refiere"}}selected{{end}}>No refiere</option>
			</select><br><br>

			<div id="regimenDiv" style="display: {{if eq .Clasificacion "si"}}block{{else}}none{{end}};">
				<label>Seleccione el régimen:</label><br>
				<select name="regimen">
					<option value="contributivo" {{if eq .Regimen "contributivo"}}selected{{end}}>Contributivo</option>
					<option value="especial o de excepción" {{if eq .Regimen "especial o de excepción"}}selected{{end}}>Especial o de excepción</option>
					<option value="fuerzas armadas" {{if eq .Regimen "fuerzas armadas"}}selected{{end}}>Fuerzas Armadas</option>
					<option value="ecopetrol" {{if eq .Regimen "ecopetrol"}}selected{{end}}>Ecopetrol</option>
					<option value="universidades publicas" {{if eq .Regimen "universidades publicas"}}selected{{end}}>Universidades públicas</option>
					<option value="magisterio" {{if eq .Regimen "magisterio"}}selected{{end}}>Magisterio</option>
					<option value="subsidiado" {{if eq .Regimen "subsidiado"}}selected{{end}}>Subsidiado</option>
					<option value="no refiere" {{if eq .Regimen "no refiere"}}selected{{end}}>No refiere</option>
				</select><br><br>
			</div>

			<input type="submit" value="Guardar">
		</form>

		<script>
			function toggleRegimen(value) {
				document.getElementById("regimenDiv").style.display = (value === "si") ? "block" : "none";
			}
		</script>
	</body>
	</html>`

	t, _ := template.New("form").Parse(tmpl)
	t.Execute(w, u)
}
