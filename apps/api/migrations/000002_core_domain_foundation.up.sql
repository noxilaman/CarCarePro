CREATE TABLE companies (
  id CHAR(36) PRIMARY KEY,
  name VARCHAR(255) NOT NULL,
  legal_name VARCHAR(255) NULL,
  phone VARCHAR(50) NULL,
  email VARCHAR(255) NULL,
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  deleted_at DATETIME(3) NULL,
  INDEX idx_companies_deleted_at (deleted_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE branches (
  id CHAR(36) PRIMARY KEY,
  company_id CHAR(36) NOT NULL,
  name VARCHAR(255) NOT NULL,
  code VARCHAR(50) NULL,
  phone VARCHAR(50) NULL,
  address TEXT NULL,
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  deleted_at DATETIME(3) NULL,
  CONSTRAINT fk_branches_company FOREIGN KEY (company_id) REFERENCES companies(id),
  UNIQUE KEY uq_branches_company_code (company_id, code),
  INDEX idx_branches_company_id (company_id),
  INDEX idx_branches_deleted_at (deleted_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE users (
  id CHAR(36) PRIMARY KEY,
  company_id CHAR(36) NOT NULL,
  name VARCHAR(255) NOT NULL,
  email VARCHAR(255) NOT NULL,
  phone VARCHAR(50) NULL,
  role VARCHAR(50) NOT NULL,
  password_hash VARCHAR(255) NULL,
  is_active BOOLEAN NOT NULL DEFAULT TRUE,
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  deleted_at DATETIME(3) NULL,
  CONSTRAINT fk_users_company FOREIGN KEY (company_id) REFERENCES companies(id),
  UNIQUE KEY uq_users_company_email (company_id, email),
  INDEX idx_users_company_id (company_id),
  INDEX idx_users_role (role),
  INDEX idx_users_deleted_at (deleted_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE user_branch_permissions (
  user_id CHAR(36) NOT NULL,
  branch_id CHAR(36) NOT NULL,
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  PRIMARY KEY (user_id, branch_id),
  CONSTRAINT fk_user_branch_permissions_user FOREIGN KEY (user_id) REFERENCES users(id),
  CONSTRAINT fk_user_branch_permissions_branch FOREIGN KEY (branch_id) REFERENCES branches(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE customers (
  id CHAR(36) PRIMARY KEY,
  company_id CHAR(36) NOT NULL,
  primary_branch_id CHAR(36) NULL,
  name VARCHAR(255) NOT NULL,
  phone VARCHAR(50) NULL,
  email VARCHAR(255) NULL,
  customer_type VARCHAR(50) NOT NULL DEFAULT 'individual',
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  deleted_at DATETIME(3) NULL,
  CONSTRAINT fk_customers_company FOREIGN KEY (company_id) REFERENCES companies(id),
  CONSTRAINT fk_customers_primary_branch FOREIGN KEY (primary_branch_id) REFERENCES branches(id),
  INDEX idx_customers_company_id (company_id),
  INDEX idx_customers_primary_branch_id (primary_branch_id),
  INDEX idx_customers_phone (phone),
  INDEX idx_customers_deleted_at (deleted_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE vehicles (
  id CHAR(36) PRIMARY KEY,
  company_id CHAR(36) NOT NULL,
  customer_id CHAR(36) NOT NULL,
  license_plate VARCHAR(50) NOT NULL,
  province VARCHAR(100) NULL,
  brand VARCHAR(100) NULL,
  model VARCHAR(100) NULL,
  color VARCHAR(100) NULL,
  year INT NULL,
  vin VARCHAR(100) NULL,
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  deleted_at DATETIME(3) NULL,
  CONSTRAINT fk_vehicles_company FOREIGN KEY (company_id) REFERENCES companies(id),
  CONSTRAINT fk_vehicles_customer FOREIGN KEY (customer_id) REFERENCES customers(id),
  UNIQUE KEY uq_vehicles_company_plate_province (company_id, license_plate, province),
  INDEX idx_vehicles_company_id (company_id),
  INDEX idx_vehicles_customer_id (customer_id),
  INDEX idx_vehicles_deleted_at (deleted_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE catalog_services (
  id CHAR(36) PRIMARY KEY,
  company_id CHAR(36) NOT NULL,
  branch_id CHAR(36) NULL,
  name VARCHAR(255) NOT NULL,
  code VARCHAR(50) NULL,
  description TEXT NULL,
  base_price DECIMAL(12,2) NULL,
  is_active BOOLEAN NOT NULL DEFAULT TRUE,
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  deleted_at DATETIME(3) NULL,
  CONSTRAINT fk_catalog_services_company FOREIGN KEY (company_id) REFERENCES companies(id),
  CONSTRAINT fk_catalog_services_branch FOREIGN KEY (branch_id) REFERENCES branches(id),
  UNIQUE KEY uq_catalog_services_company_branch_code (company_id, branch_id, code),
  INDEX idx_catalog_services_company_id (company_id),
  INDEX idx_catalog_services_branch_id (branch_id),
  INDEX idx_catalog_services_deleted_at (deleted_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE workflows (
  id CHAR(36) PRIMARY KEY,
  company_id CHAR(36) NOT NULL,
  branch_id CHAR(36) NULL,
  name VARCHAR(255) NOT NULL,
  is_default BOOLEAN NOT NULL DEFAULT FALSE,
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  deleted_at DATETIME(3) NULL,
  CONSTRAINT fk_workflows_company FOREIGN KEY (company_id) REFERENCES companies(id),
  CONSTRAINT fk_workflows_branch FOREIGN KEY (branch_id) REFERENCES branches(id),
  INDEX idx_workflows_company_id (company_id),
  INDEX idx_workflows_branch_id (branch_id),
  INDEX idx_workflows_deleted_at (deleted_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE workflow_steps (
  id CHAR(36) PRIMARY KEY,
  workflow_id CHAR(36) NOT NULL,
  name VARCHAR(255) NOT NULL,
  position INT NOT NULL,
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  CONSTRAINT fk_workflow_steps_workflow FOREIGN KEY (workflow_id) REFERENCES workflows(id),
  UNIQUE KEY uq_workflow_steps_workflow_position (workflow_id, position)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE work_zones (
  id CHAR(36) PRIMARY KEY,
  company_id CHAR(36) NOT NULL,
  branch_id CHAR(36) NOT NULL,
  name VARCHAR(255) NOT NULL,
  code VARCHAR(50) NULL,
  is_active BOOLEAN NOT NULL DEFAULT TRUE,
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  deleted_at DATETIME(3) NULL,
  CONSTRAINT fk_work_zones_company FOREIGN KEY (company_id) REFERENCES companies(id),
  CONSTRAINT fk_work_zones_branch FOREIGN KEY (branch_id) REFERENCES branches(id),
  UNIQUE KEY uq_work_zones_branch_code (branch_id, code),
  INDEX idx_work_zones_company_id (company_id),
  INDEX idx_work_zones_branch_id (branch_id),
  INDEX idx_work_zones_deleted_at (deleted_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE bookings (
  id CHAR(36) PRIMARY KEY,
  company_id CHAR(36) NOT NULL,
  branch_id CHAR(36) NOT NULL,
  customer_id CHAR(36) NOT NULL,
  vehicle_id CHAR(36) NOT NULL,
  scheduled_at DATETIME(3) NOT NULL,
  status VARCHAR(50) NOT NULL DEFAULT 'scheduled',
  notes TEXT NULL,
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  deleted_at DATETIME(3) NULL,
  CONSTRAINT fk_bookings_company FOREIGN KEY (company_id) REFERENCES companies(id),
  CONSTRAINT fk_bookings_branch FOREIGN KEY (branch_id) REFERENCES branches(id),
  CONSTRAINT fk_bookings_customer FOREIGN KEY (customer_id) REFERENCES customers(id),
  CONSTRAINT fk_bookings_vehicle FOREIGN KEY (vehicle_id) REFERENCES vehicles(id),
  INDEX idx_bookings_company_id (company_id),
  INDEX idx_bookings_branch_id (branch_id),
  INDEX idx_bookings_scheduled_at (scheduled_at),
  INDEX idx_bookings_status (status),
  INDEX idx_bookings_deleted_at (deleted_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE jobs (
  id CHAR(36) PRIMARY KEY,
  company_id CHAR(36) NOT NULL,
  branch_id CHAR(36) NOT NULL,
  booking_id CHAR(36) NULL,
  customer_id CHAR(36) NOT NULL,
  vehicle_id CHAR(36) NOT NULL,
  workflow_step_id CHAR(36) NULL,
  job_number VARCHAR(50) NOT NULL,
  status VARCHAR(50) NOT NULL DEFAULT 'open',
  opened_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  closed_at DATETIME(3) NULL,
  notes TEXT NULL,
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  deleted_at DATETIME(3) NULL,
  CONSTRAINT fk_jobs_company FOREIGN KEY (company_id) REFERENCES companies(id),
  CONSTRAINT fk_jobs_branch FOREIGN KEY (branch_id) REFERENCES branches(id),
  CONSTRAINT fk_jobs_booking FOREIGN KEY (booking_id) REFERENCES bookings(id),
  CONSTRAINT fk_jobs_customer FOREIGN KEY (customer_id) REFERENCES customers(id),
  CONSTRAINT fk_jobs_vehicle FOREIGN KEY (vehicle_id) REFERENCES vehicles(id),
  CONSTRAINT fk_jobs_workflow_step FOREIGN KEY (workflow_step_id) REFERENCES workflow_steps(id),
  UNIQUE KEY uq_jobs_company_job_number (company_id, job_number),
  INDEX idx_jobs_company_id (company_id),
  INDEX idx_jobs_branch_id (branch_id),
  INDEX idx_jobs_status (status),
  INDEX idx_jobs_opened_at (opened_at),
  INDEX idx_jobs_deleted_at (deleted_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE service_items (
  id CHAR(36) PRIMARY KEY,
  job_id CHAR(36) NOT NULL,
  catalog_service_id CHAR(36) NULL,
  name VARCHAR(255) NOT NULL,
  status VARCHAR(50) NOT NULL DEFAULT 'pending',
  price DECIMAL(12,2) NULL,
  assigned_user_id CHAR(36) NULL,
  work_zone_id CHAR(36) NULL,
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  deleted_at DATETIME(3) NULL,
  CONSTRAINT fk_service_items_job FOREIGN KEY (job_id) REFERENCES jobs(id),
  CONSTRAINT fk_service_items_catalog_service FOREIGN KEY (catalog_service_id) REFERENCES catalog_services(id),
  CONSTRAINT fk_service_items_assigned_user FOREIGN KEY (assigned_user_id) REFERENCES users(id),
  CONSTRAINT fk_service_items_work_zone FOREIGN KEY (work_zone_id) REFERENCES work_zones(id),
  INDEX idx_service_items_job_id (job_id),
  INDEX idx_service_items_status (status),
  INDEX idx_service_items_deleted_at (deleted_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE photos (
  id CHAR(36) PRIMARY KEY,
  company_id CHAR(36) NOT NULL,
  branch_id CHAR(36) NULL,
  job_id CHAR(36) NULL,
  vehicle_id CHAR(36) NULL,
  customer_id CHAR(36) NULL,
  service_item_id CHAR(36) NULL,
  storage_key VARCHAR(500) NOT NULL,
  caption VARCHAR(255) NULL,
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  CONSTRAINT fk_photos_company FOREIGN KEY (company_id) REFERENCES companies(id),
  CONSTRAINT fk_photos_branch FOREIGN KEY (branch_id) REFERENCES branches(id),
  CONSTRAINT fk_photos_job FOREIGN KEY (job_id) REFERENCES jobs(id),
  CONSTRAINT fk_photos_vehicle FOREIGN KEY (vehicle_id) REFERENCES vehicles(id),
  CONSTRAINT fk_photos_customer FOREIGN KEY (customer_id) REFERENCES customers(id),
  CONSTRAINT fk_photos_service_item FOREIGN KEY (service_item_id) REFERENCES service_items(id),
  INDEX idx_photos_company_id (company_id),
  INDEX idx_photos_job_id (job_id),
  INDEX idx_photos_vehicle_id (vehicle_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE qc_checks (
  id CHAR(36) PRIMARY KEY,
  job_id CHAR(36) NOT NULL,
  checked_by_user_id CHAR(36) NULL,
  status VARCHAR(50) NOT NULL DEFAULT 'pending',
  notes TEXT NULL,
  checked_at DATETIME(3) NULL,
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  CONSTRAINT fk_qc_checks_job FOREIGN KEY (job_id) REFERENCES jobs(id),
  CONSTRAINT fk_qc_checks_checked_by_user FOREIGN KEY (checked_by_user_id) REFERENCES users(id),
  INDEX idx_qc_checks_job_id (job_id),
  INDEX idx_qc_checks_status (status)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE audit_events (
  id CHAR(36) PRIMARY KEY,
  company_id CHAR(36) NOT NULL,
  branch_id CHAR(36) NULL,
  actor_user_id CHAR(36) NULL,
  event_type VARCHAR(100) NOT NULL,
  entity_type VARCHAR(100) NOT NULL,
  entity_id CHAR(36) NOT NULL,
  metadata JSON NULL,
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  CONSTRAINT fk_audit_events_company FOREIGN KEY (company_id) REFERENCES companies(id),
  CONSTRAINT fk_audit_events_branch FOREIGN KEY (branch_id) REFERENCES branches(id),
  CONSTRAINT fk_audit_events_actor_user FOREIGN KEY (actor_user_id) REFERENCES users(id),
  INDEX idx_audit_events_company_id (company_id),
  INDEX idx_audit_events_branch_id (branch_id),
  INDEX idx_audit_events_actor_user_id (actor_user_id),
  INDEX idx_audit_events_entity (entity_type, entity_id),
  INDEX idx_audit_events_created_at (created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE export_jobs (
  id CHAR(36) PRIMARY KEY,
  company_id CHAR(36) NOT NULL,
  requested_by_user_id CHAR(36) NOT NULL,
  export_type VARCHAR(100) NOT NULL,
  status VARCHAR(50) NOT NULL DEFAULT 'pending',
  storage_key VARCHAR(500) NULL,
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  completed_at DATETIME(3) NULL,
  CONSTRAINT fk_export_jobs_company FOREIGN KEY (company_id) REFERENCES companies(id),
  CONSTRAINT fk_export_jobs_requested_by_user FOREIGN KEY (requested_by_user_id) REFERENCES users(id),
  INDEX idx_export_jobs_company_id (company_id),
  INDEX idx_export_jobs_requested_by_user_id (requested_by_user_id),
  INDEX idx_export_jobs_status (status)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
