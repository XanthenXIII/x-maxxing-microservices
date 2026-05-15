#include "oatpp/web/server/HttpConnectionHandler.hpp"
#include "oatpp/network/Server.hpp"
#include "oatpp/network/tcp/server/ConnectionProvider.hpp"
#include "oatpp/parser/json/mapping/ObjectMapper.hpp"
#include "oatpp/core/macro/codegen.hpp"
#include "oatpp/core/macro/component.hpp"
#include "oatpp/web/server/api/ApiController.hpp"
#include "oatpp-sqlite/orm.hpp"
#include <cstdlib>

#include OATPP_CODEGEN_BEGIN(DTO)

class UserDto : public oatpp::DTO {
    DTO_INIT(UserDto, DTO)
    DTO_FIELD(Int64, id);
    DTO_FIELD(String, username);
    DTO_FIELD(String, email);
    DTO_FIELD(String, created_at);
};

class CreateUserDto : public oatpp::DTO {
    DTO_INIT(CreateUserDto, DTO)
    DTO_FIELD(String, username);
    DTO_FIELD(String, email);
    DTO_FIELD(String, password);
};

class ResponseDto : public oatpp::DTO {
    DTO_INIT(ResponseDto, DTO)
    DTO_FIELD(Int64, id);
    DTO_FIELD(String, message);
    DTO_FIELD(String, error);
};

class HealthDto : public oatpp::DTO {
    DTO_INIT(HealthDto, DTO)
    DTO_FIELD(String, status);
    DTO_FIELD(String, service);
};

#include OATPP_CODEGEN_END(DTO)

#include OATPP_CODEGEN_BEGIN(DbClient)

class UserDb : public oatpp::orm::DbClient {
public:
    UserDb(const std::shared_ptr<oatpp::orm::Executor>& executor) : oatpp::orm::DbClient(executor) {
        executor->execute("CREATE TABLE IF NOT EXISTS users (id INTEGER PRIMARY KEY AUTOINCREMENT, username TEXT UNIQUE NOT NULL, email TEXT UNIQUE NOT NULL, password_hash TEXT NOT NULL, created_at DATETIME DEFAULT CURRENT_TIMESTAMP)", {});
    }
    QUERY(createUser, "INSERT INTO users (username, email, password_hash) VALUES (:username, :email, :password);", PARAM(oatpp::String, username), PARAM(oatpp::String, email), PARAM(oatpp::String, password))
    QUERY(getUserById, "SELECT id, username, email, created_at FROM users WHERE id = :id;", PARAM(oatpp::Int64, id))
    QUERY(updateUser, "UPDATE users SET username = COALESCE(:username, username), email = COALESCE(:email, email), password_hash = COALESCE(:password, password_hash) WHERE id = :id;", PARAM(oatpp::String, username), PARAM(oatpp::String, email), PARAM(oatpp::String, password), PARAM(oatpp::Int64, id))
    QUERY(deleteUser, "DELETE FROM users WHERE id = :id;", PARAM(oatpp::Int64, id))
    QUERY(getLastInsertId, "SELECT last_insert_rowid();")
};

#include OATPP_CODEGEN_END(DbClient)

#include OATPP_CODEGEN_BEGIN(ApiController)

class UserController : public oatpp::web::server::api::ApiController {
private:
    std::shared_ptr<UserDb> m_db;
public:
    UserController(const std::shared_ptr<ObjectMapper>& om, const std::shared_ptr<UserDb>& db) : ApiController(om), m_db(db) {}
    static std::shared_ptr<UserController> createShared(const std::shared_ptr<ObjectMapper>& om, const std::shared_ptr<UserDb>& db) { return std::make_shared<UserController>(om, db); }

    ENDPOINT("GET", "/health", health) {
        auto dto = HealthDto::createShared();
        dto->status = "UP"; dto->service = "user-management-service";
        return createDtoResponse(Status::CODE_200, dto);
    }

    ENDPOINT("POST", "/users", createUser, BODY_DTO(oatpp::Object<CreateUserDto>, userDto)) {
        try {
            m_db->createUser(userDto->username, userDto->email, userDto->password);
            auto idResult = m_db->getLastInsertId();
            auto idRow = idResult->fetch<oatpp::Vector<oatpp::Vector<oatpp::String>>>();
            auto response = ResponseDto::createShared();
            if (idRow && idRow->size() > 0 && (*idRow)[0]->size() > 0) response->id = std::stoll((*(*idRow)[0])[0]->c_str());
            response->message = "User created";
            return createDtoResponse(Status::CODE_201, response);
        } catch (const std::exception& e) {
            auto r = ResponseDto::createShared(); r->error = e.what();
            return createDtoResponse(Status::CODE_400, r);
        }
    }

    ENDPOINT("GET", "/users/{id}", getUser, PATH(Int64, id)) {
        auto result = m_db->getUserById(id);
        auto users = result->fetch<oatpp::Vector<oatpp::Object<UserDto>>>();
        if (users && users->size() > 0) return createDtoResponse(Status::CODE_200, (*users)[0]);
        auto r = ResponseDto::createShared(); r->error = "Not found";
        return createDtoResponse(Status::CODE_404, r);
    }

    ENDPOINT("PUT", "/users/{id}", updateUser, PATH(Int64, id), BODY_DTO(oatpp::Object<CreateUserDto>, dto)) {
        m_db->updateUser(dto->username, dto->email, dto->password, id);
        auto r = ResponseDto::createShared(); r->id = id; r->message = "Updated";
        return createDtoResponse(Status::CODE_200, r);
    }

    ENDPOINT("DELETE", "/users/{id}", deleteUser, PATH(Int64, id)) {
        m_db->deleteUser(id);
        auto r = ResponseDto::createShared(); r->id = id; r->message = "Deleted";
        return createDtoResponse(Status::CODE_200, r);
    }
};

#include OATPP_CODEGEN_END(ApiController)

class CorsInterceptor : public oatpp::web::server::interceptor::ResponseInterceptor {
public:
    std::shared_ptr<OutgoingResponse> intercept(const std::shared_ptr<IncomingRequest>&, const std::shared_ptr<OutgoingResponse>& r) override {
        r->putHeader("Access-Control-Allow-Origin", "*");
        r->putHeader("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS");
        r->putHeader("Access-Control-Allow-Headers", "Content-Type, Authorization");
        return r;
    }
};

class AppComponent {
public:
    OATPP_CREATE_COMPONENT(std::shared_ptr<oatpp::network::ServerConnectionProvider>, scp)([] {
        return oatpp::network::tcp::server::ConnectionProvider::createShared({"0.0.0.0", (oatpp::UInt16)(std::getenv("PORT") ? std::atoi(std::getenv("PORT")) : 8081), oatpp::network::Address::IP_4});
    }());
    OATPP_CREATE_COMPONENT(std::shared_ptr<oatpp::web::server::HttpRouter>, router)([] { return oatpp::web::server::HttpRouter::createShared(); }());
    OATPP_CREATE_COMPONENT(std::shared_ptr<oatpp::network::ConnectionHandler>, handler)([] {
        OATPP_COMPONENT(std::shared_ptr<oatpp::web::server::HttpRouter>, r);
        auto h = oatpp::web::server::HttpConnectionHandler::createShared(r);
        h->addResponseInterceptor(std::make_shared<CorsInterceptor>());
        return h;
    }());
    OATPP_CREATE_COMPONENT(std::shared_ptr<oatpp::data::mapping::ObjectMapper>, om)([] { return oatpp::parser::json::mapping::ObjectMapper::createShared(); }());
    OATPP_CREATE_COMPONENT(std::shared_ptr<oatpp::orm::Executor>, exec)([] {
        auto cp = std::make_shared<oatpp::sqlite::ConnectionProvider>(std::getenv("DB_PATH") ? std::getenv("DB_PATH") : "/data/userdb.sqlite");
        return std::make_shared<oatpp::sqlite::Executor>(cp);
    }());
    OATPP_CREATE_COMPONENT(std::shared_ptr<UserDb>, db)([] { OATPP_COMPONENT(std::shared_ptr<oatpp::orm::Executor>, e); return std::make_shared<UserDb>(e); }());
};

void run() {
    AppComponent c;
    OATPP_COMPONENT(std::shared_ptr<oatpp::web::server::HttpRouter>, router);
    OATPP_COMPONENT(std::shared_ptr<oatpp::data::mapping::ObjectMapper>, om);
    OATPP_COMPONENT(std::shared_ptr<UserDb>, db);
    router->addController(UserController::createShared(om, db));
    OATPP_COMPONENT(std::shared_ptr<oatpp::network::ConnectionHandler>, ch);
    OATPP_COMPONENT(std::shared_ptr<oatpp::network::ServerConnectionProvider>, cp);
    oatpp::network::Server server(cp, ch);
    OATPP_LOGI("UMS", "👤 Running on port %s", cp->getProperty("port").getData());
    server.run();
}

int main() { oatpp::base::Environment::init(); run(); oatpp::base::Environment::destroy(); return 0; }
