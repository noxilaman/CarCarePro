# Context Glossary

## Company

A Company is the primary tenant of the SaaS. It represents an automotive service business or shop that can own one or more Branches and is the top-level boundary for business data.

## Branch

A Branch is an operating location owned by a Company. Branches are not separate tenants, but many records may be scoped to a Branch for operations and reporting.

## Company Owner

A Company Owner is a User who owns or administers a Company. A Company Owner may manage multiple Branches under the same Company.

## Customer

A Customer is a client of a Company or Branch who receives automotive services. A Customer may own or be responsible for multiple Vehicles.

## Vehicle

A Vehicle is an automobile associated with a Customer. A Customer may have multiple Vehicles.

## Photo

A Photo is an image attached to a Job, Vehicle, Customer, or Service Item as service evidence or service history.

## QC

QC is an internal quality check performed before returning a Vehicle to the Customer. It is part of service operations and is not a customer review.

## User

A User is a login account used by a person who works in the system. A User belongs to a Company and may have permissions scoped to one or more Branches.

## Technician

A Technician is a User who performs service or repair work. A Technician may later be assigned to Jobs, Service Items, or Work Zones.

## Job

A Job is a service work order for one Vehicle at one Branch during a specific service visit. A Job may contain multiple Service Items.

## Booking

A Booking is a scheduled appointment for a Customer or Vehicle before service begins. A Booking may be converted into a Job, while some Jobs may be created directly from walk-in service without a Booking.

## Check-in

Check-in is the intake process for receiving a Vehicle at a Branch. It may start from a Booking or a walk-in and results in opening a Job with the relevant Customer, Vehicle, Photo, and requested service information.

## Service Item

A Service Item is an individual service line within a Job, such as washing, oil change, coating, inspection, or repair.

## Catalog Service

A Catalog Service is a service offering configured by a Company or Branch, such as car wash, oil change, coating, inspection, or repair. When selected for a Job, it becomes a Service Item.

## Workflow

A Workflow is the ordered set of steps that defines how a Job moves through service operations.

## Workflow Step

A Workflow Step is one stage inside a Workflow. A Job is at one Workflow Step at a time.

## Work Zone

A Work Zone is an operational area or station inside a Branch, such as a wash bay, repair bay, coating area, or quality control point. Work Zones can be used later to schedule or assign Jobs and Service Items.

## Dashboard

A Dashboard is an operational summary view. A Company Owner can view all Branches in the Company, while other Users see data according to their Branch permissions.

## Audit Event

An Audit Event is a record of an important action performed by a User or the system. Audit Events support later traceability for changes such as Job status updates, Customer or Vehicle edits, and permission-related actions.

## Security

Security is the domain of access control, roles, permissions, session or token policy, and audit-sensitive actions for Users inside a Company.

## Export

Export is the ability to extract selected operational data from the system for reporting or external use. Import is not part of the current domain scope.
