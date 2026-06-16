# gRPC - Golang Microservice

This project is a microservice implementation using **Golang** and **gRPC**. The architecture is built using a **Clean Architecture** approach and is supported by **Dependency Injection** to keep the codebase clean, modular, and production-ready.

## 🛠️ Tech Stack
* **Language:** Golang (Go 1.26+)
* **RPC Framework:** gRPC & Protocol Buffers (Protobuf)
* **Database:** PostgreSQL
* **ORM:** Bun ORM
* **Dependency Injection:** Uber FX
* **Validation:** Protovalidate (`protoc-gen-validate`)
* **Security:** Bcrypt (Password Hashing) & JWT (Authentication)

---

## 🚀 Prerequisites
Before running this project, ensure your system has the following installed:
1. **Golang**
2. **PostgreSQL** (Local or cloud database like Supabase)
3. **Make** (To execute Makefile commands)
4. **Postman v12+** (For gRPC endpoint testing)

*(Note: You only need to install `protoc` and related Go plugins if you intend to modify or add contracts in the `.proto` files)*

---

## ⚙️ Installation & Setup

**1. Clone the Repository**
```bash
git clone <your-repository-url>
cd try-grpc
```

**2. Environment Configuration**

Create a .env file in the project's root directory, copy the following format, and adjust it with your database credentials:

```bash
PORT=
DATABASE_URL=
JWT_SECRET=
```

**3. Install Dependencies**

Download all required Go modules:

```bash
go mod tidy
```

**4. Run Database Migration**

Create the users table in PostgreSQL by running:

```bash
make migrate-up
```

_(Use make migrate-down if you need to drop the table)._

**5. Start the gRPC Server**

```bash
make run
```

If successful, the terminal will display the message: `gRPC server is starting {"port": "50051"}`.

## 🧪 Testing with Postman

This project is equipped with gRPC Server Reflection. You do not need to manually upload the .proto file to Postman.

1. Open Postman, click the New button -> select gRPC Request. 
2. Enter the server URL: localhost:50051. 
3. Go to the Service Definition tab (located below the URL input). 
4. Check the "Use server reflection" box. 
5. Click the method dropdown menu next to the URL, and select the method you want to test (e.g., user.UserService/CreateUser). 
6. Enter your JSON payload in the Message tab (if required), then click Invoke.

## 🏗️ Development Guide: Adding New Features / Modules

If you want to add a new RPC or create a new module/entity other than User, follow this development cycle:

**Step 1: Write the Contract (`.proto` file)**
- Open the proto/ folder and edit the existing file (or create a new .proto file for a different module). 
- Define the message (Request & Response) along with its validation rules (validate.rules). 
- Define the rpc inside the service block.

**Step 2: Generate Go Code**

Open the terminal and run:

```bash
make gen-proto
```

_This command will automatically update the contents of the pb/ folder._

**Step 3: Write the Business Logic (Golang)**
- Model: Adjust the database structure in internal/model/. 
- Repository: Write database queries in internal/repository/. 
- Service: Write the core business logic and call the .Validate() function from the request in internal/service/.

**Step 4: Register the Service (If Creating a New Module/Service)**

If you are creating an entirely new gRPC service (e.g., ProductService), make sure to:
1. Register it in internal/server/grpc.go using the pb.Register<ServiceName>Server(...) function. 
2. Inject its dependencies via Uber FX inside cmd/api/main.go.