-- Sky Takeout Go - 数据库初始化脚本
-- 适用于 PostgreSQL

-- ==================== 员工表 ====================
CREATE TABLE IF NOT EXISTS employee (
    id          BIGSERIAL    PRIMARY KEY,
    name        VARCHAR(32)  NOT NULL,
    username    VARCHAR(32)  NOT NULL UNIQUE,
    password    VARCHAR(64)  NOT NULL DEFAULT '',
    phone       VARCHAR(11),
    sex         VARCHAR(2),
    id_number   VARCHAR(18),
    status      SMALLINT     DEFAULT 1,
    create_time TIMESTAMP,
    update_time TIMESTAMP,
    create_user BIGINT,
    update_user BIGINT
);
COMMENT ON TABLE  employee     IS '员工表';
COMMENT ON COLUMN employee.status IS '状态: 1=启用, 0=禁用';
COMMENT ON TABLE  employee     IS '员工表';
COMMENT ON COLUMN employee.status IS '状态: 1=启用, 0=禁用';

-- ==================== 分类表 ====================
CREATE TABLE IF NOT EXISTS category (
    id          BIGSERIAL    PRIMARY KEY,
    type        INT          NOT NULL DEFAULT 1,
    name        VARCHAR(32)  NOT NULL,
    sort        INT          NOT NULL DEFAULT 0,
    status      INT          NOT NULL DEFAULT 1,
    create_time TIMESTAMP    NOT NULL DEFAULT CURRENT_TIMESTAMP,
    update_time TIMESTAMP    NOT NULL DEFAULT CURRENT_TIMESTAMP,
    create_user BIGINT       NOT NULL,
    update_user BIGINT       NOT NULL
);
COMMENT ON TABLE  category          IS '分类表';
COMMENT ON COLUMN category.type     IS '类型: 1=菜品分类, 2=套餐分类';
COMMENT ON COLUMN category.status   IS '状态: 1=启用, 0=禁用';

CREATE UNIQUE INDEX IF NOT EXISTS idx_category_name ON category(name);

-- ==================== 菜品表 ====================
CREATE TABLE IF NOT EXISTS dish (
    id          BIGSERIAL    PRIMARY KEY,
    name        VARCHAR(64)  NOT NULL,
    category_id BIGINT       NOT NULL REFERENCES category(id),
    price       DECIMAL(10,2) NOT NULL DEFAULT 0,
    image       VARCHAR(255) NOT NULL DEFAULT '',
    description VARCHAR(512) NOT NULL DEFAULT '',
    status      INT          NOT NULL DEFAULT 1,
    create_time TIMESTAMP    NOT NULL DEFAULT CURRENT_TIMESTAMP,
    update_time TIMESTAMP    NOT NULL DEFAULT CURRENT_TIMESTAMP,
    create_user BIGINT       NOT NULL,
    update_user BIGINT       NOT NULL
);
COMMENT ON TABLE  dish          IS '菜品表';
COMMENT ON COLUMN dish.status   IS '状态: 1=启售, 0=停售';

CREATE INDEX IF NOT EXISTS idx_dish_category_id ON dish(category_id);

-- ==================== 菜品口味表 ====================
CREATE TABLE IF NOT EXISTS dish_flavor (
    id       BIGSERIAL    PRIMARY KEY,
    dish_id  BIGINT       NOT NULL REFERENCES dish(id) ON DELETE CASCADE,
    name     VARCHAR(64)  NOT NULL,
    value    VARCHAR(512) NOT NULL DEFAULT ''
);
COMMENT ON TABLE dish_flavor IS '菜品口味表';

CREATE INDEX IF NOT EXISTS idx_dish_flavor_dish_id ON dish_flavor(dish_id);

-- ==================== 套餐表 ====================
CREATE TABLE IF NOT EXISTS setmeal (
    id          BIGSERIAL     PRIMARY KEY,
    category_id BIGINT        NOT NULL REFERENCES category(id),
    name        VARCHAR(64)   NOT NULL,
    price       DECIMAL(10,2) NOT NULL DEFAULT 0,
    status      INT           NOT NULL DEFAULT 1,
    description VARCHAR(512)  NOT NULL DEFAULT '',
    image       VARCHAR(255)  NOT NULL DEFAULT '',
    create_time TIMESTAMP     NOT NULL DEFAULT CURRENT_TIMESTAMP,
    update_time TIMESTAMP     NOT NULL DEFAULT CURRENT_TIMESTAMP,
    create_user BIGINT        NOT NULL,
    update_user BIGINT        NOT NULL
);
COMMENT ON TABLE  setmeal          IS '套餐表';
COMMENT ON COLUMN setmeal.status   IS '状态: 1=启售, 0=停售';

-- ==================== 套餐菜品关系表 ====================
CREATE TABLE IF NOT EXISTS setmeal_dish (
    id         BIGSERIAL     PRIMARY KEY,
    setmeal_id BIGINT        NOT NULL REFERENCES setmeal(id) ON DELETE CASCADE,
    dish_id    BIGINT        NOT NULL REFERENCES dish(id),
    name       VARCHAR(64)   NOT NULL DEFAULT '',
    price      DECIMAL(10,2) NOT NULL DEFAULT 0,
    copies     INT           NOT NULL DEFAULT 1
);
COMMENT ON TABLE setmeal_dish IS '套餐菜品关系表';

CREATE INDEX IF NOT EXISTS idx_setmeal_dish_setmeal_id ON setmeal_dish(setmeal_id);

-- ==================== 用户表 ====================
CREATE TABLE IF NOT EXISTS "user" (
    id          BIGSERIAL    PRIMARY KEY,
    openid      VARCHAR(128) NOT NULL DEFAULT '',
    name        VARCHAR(64)  NOT NULL DEFAULT '',
    phone       VARCHAR(11)  NOT NULL DEFAULT '',
    sex         VARCHAR(2)   NOT NULL DEFAULT '男',
    id_number   VARCHAR(18)  NOT NULL DEFAULT '',
    avatar      VARCHAR(255) NOT NULL DEFAULT '',
    create_time TIMESTAMP    NOT NULL DEFAULT CURRENT_TIMESTAMP
);
COMMENT ON TABLE "user" IS '用户表';

CREATE UNIQUE INDEX IF NOT EXISTS idx_user_openid ON "user"(openid);

-- ==================== 地址簿表 ====================
CREATE TABLE IF NOT EXISTS address_book (
    id            BIGSERIAL    PRIMARY KEY,
    user_id       BIGINT       NOT NULL REFERENCES "user"(id),
    consignee     VARCHAR(32)  NOT NULL,
    sex           VARCHAR(2)   NOT NULL,
    phone         VARCHAR(11)  NOT NULL,
    province_code VARCHAR(12)  NOT NULL DEFAULT '',
    province_name VARCHAR(32)  NOT NULL DEFAULT '',
    city_code     VARCHAR(12)  NOT NULL DEFAULT '',
    city_name     VARCHAR(32)  NOT NULL DEFAULT '',
    district_code VARCHAR(12)  NOT NULL DEFAULT '',
    district_name VARCHAR(32)  NOT NULL DEFAULT '',
    detail        VARCHAR(256) NOT NULL DEFAULT '',
    label         VARCHAR(32)  NOT NULL DEFAULT '',
    is_default    INT          NOT NULL DEFAULT 0
);
COMMENT ON TABLE  address_book          IS '地址簿表';
COMMENT ON COLUMN address_book.is_default IS '是否默认: 1=是, 0=否';

CREATE INDEX IF NOT EXISTS idx_address_book_user_id ON address_book(user_id);

-- ==================== 购物车表 ====================
CREATE TABLE IF NOT EXISTS shopping_cart (
    id          BIGSERIAL     PRIMARY KEY,
    name        VARCHAR(64)   NOT NULL DEFAULT '',
    image       VARCHAR(255)  NOT NULL DEFAULT '',
    user_id     BIGINT        NOT NULL,
    dish_id     BIGINT,
    setmeal_id  BIGINT,
    dish_flavor VARCHAR(64)   NOT NULL DEFAULT '',
    number      INT           NOT NULL DEFAULT 1,
    amount      DECIMAL(10,2) NOT NULL DEFAULT 0,
    create_time TIMESTAMP     NOT NULL DEFAULT CURRENT_TIMESTAMP
);
COMMENT ON TABLE shopping_cart IS '购物车表';

CREATE INDEX IF NOT EXISTS idx_shopping_cart_user_id ON shopping_cart(user_id);

-- ==================== 订单表 ====================
CREATE TABLE IF NOT EXISTS orders (
    id                     BIGSERIAL      PRIMARY KEY,
    number                 VARCHAR(64)    NOT NULL UNIQUE,
    status                 INT            NOT NULL DEFAULT 1,
    user_id                BIGINT         NOT NULL,
    address_book_id        BIGINT         NOT NULL,
    order_time             TIMESTAMP      NOT NULL DEFAULT CURRENT_TIMESTAMP,
    checkout_time          TIMESTAMP,
    pay_method             INT            NOT NULL DEFAULT 1,
    pay_status             INT            NOT NULL DEFAULT 0,
    amount                 DECIMAL(10,2)  NOT NULL DEFAULT 0,
    remark                 VARCHAR(512)   NOT NULL DEFAULT '',
    phone                  VARCHAR(11)    NOT NULL,
    address                VARCHAR(512)   NOT NULL,
    consignee              VARCHAR(32)    NOT NULL,
    cancel_reason          VARCHAR(512)   NOT NULL DEFAULT '',
    rejection_reason       VARCHAR(512)   NOT NULL DEFAULT '',
    cancel_time            TIMESTAMP,
    estimated_delivery_time TIMESTAMP,
    delivery_status        INT            NOT NULL DEFAULT 1,
    delivery_time          TIMESTAMP,
    pack_amount            DECIMAL(10,2)  NOT NULL DEFAULT 0,
    tableware_number       INT            NOT NULL DEFAULT 1,
    tableware_status       INT            NOT NULL DEFAULT 0
);
COMMENT ON TABLE  orders IS '订单表';
-- 状态: 1=待付款, 2=待接单, 3=已接单/待派送, 4=派送中, 5=已完成, 6=已取消
COMMENT ON COLUMN orders.status         IS '订单状态: 1-待付款 2-待接单 3-待派送 4-派送中 5-已完成 6-已取消';
COMMENT ON COLUMN orders.pay_method     IS '支付方式: 1-微信, 2-支付宝';
COMMENT ON COLUMN orders.pay_status     IS '支付状态: 0-未支付, 1-已支付';

CREATE INDEX IF NOT EXISTS idx_orders_user_id  ON orders(user_id);
CREATE INDEX IF NOT EXISTS idx_orders_status   ON orders(status);
CREATE INDEX IF NOT EXISTS idx_orders_number   ON orders(number);

-- ==================== 订单明细表 ====================
CREATE TABLE IF NOT EXISTS order_detail (
    id          BIGSERIAL     PRIMARY KEY,
    name        VARCHAR(64)   NOT NULL DEFAULT '',
    image       VARCHAR(255)  NOT NULL DEFAULT '',
    order_id    BIGINT        NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    dish_id     BIGINT,
    setmeal_id  BIGINT,
    dish_flavor VARCHAR(64)   NOT NULL DEFAULT '',
    number      INT           NOT NULL DEFAULT 1,
    amount      DECIMAL(10,2) NOT NULL DEFAULT 0
);
COMMENT ON TABLE order_detail IS '订单明细表';

CREATE INDEX IF NOT EXISTS idx_order_detail_order_id ON order_detail(order_id);

-- ==================== 初始数据 ====================
-- 初始管理员账号 (密码: 123456, bcrypt 加密)
INSERT INTO employee (id, name, username, password, phone, sex, id_number, status, create_time, update_time, create_user, update_user)
VALUES (1, '管理员', 'admin',
        '$2a$10$1lAV8IUROz1u8tRNOtk4J.gP4SnvLr3KE/ctF/b/PVG8VWZjNwo72',
        '13800000000', '男', '110101199001010011', 1,
        CURRENT_TIMESTAMP, CURRENT_TIMESTAMP, 1, 1)
ON CONFLICT (id) DO NOTHING;

-- 确保序列从最大值开始，避免冲突
SELECT setval('employee_id_seq', (SELECT MAX(id) FROM employee));
