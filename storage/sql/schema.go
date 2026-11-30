package sql

import (
	"crypto/sha1"
	"fmt"
)

type migration struct {
	key   string
	query string
}

func migQuery(query string) migration {
	return migration{
		key:   fmt.Sprintf("%x", sha1.Sum([]byte(query)))[0:8],
		query: query,
	}
}

func migrations() []migration {
	var queries []migration

	// Memberships
	queries = append(queries, migQuery("create table workspace_memberships ("+
		"user        varchar(64)                           not null,"+
		"workspace   varchar(64)                           not null,"+
		"type        varchar(20) default ''                not null,"+
		"partner_id  varchar(64) default ''                not null,"+
		"since       datetime    default CURRENT_TIMESTAMP not null,"+
		"state       varchar(20) default 0                 not null,"+
		"state_since datetime    default CURRENT_TIMESTAMP not null,"+
		"PRIMARY KEY (`user`, `workspace`)"+
		");"))
	queries = append(queries, migQuery(`create index user_index on workspace_memberships(user);`))
	queries = append(queries, migQuery(`create index workspace_index on workspace_memberships(workspace);`))

	// Workspaces
	queries = append(queries, migQuery("create table workspaces ("+
		"uuid                  varchar(64) not null,"+
		"name                  varchar(50) null,"+
		"alias                 varchar(50) null,"+
		"domain                varchar(120) null,"+
		"icon                  varchar(255) null,"+
		"installedApplications text null,"+
		"defaultApp            varchar(120) null,"+
		"systemVendors         varchar(120) null,"+
		"footerParts           text null,"+
		"PRIMARY KEY (`uuid`)"+
		");"))
	queries = append(queries, migQuery(`create index workspaces_alias on workspaces(alias);`))

	// Auth Data
	queries = append(queries, migQuery("create table auth_data ("+
		"`workspace` varchar(64) not null,"+
		"`user`      varchar(64) null,"+
		"`vendor`    varchar(64) not null,"+
		"`app`       varchar(64) null,"+
		"`key`       varchar(64) not null,"+
		"`value`     text        not null,"+
		"PRIMARY KEY (`workspace`, `vendor`, `app`, `user`, `key`)"+
		");"))
	queries = append(queries, migQuery("create unique index `wuvak` on auth_data(`workspace`, `user`, `vendor`, `app`, `key`);"))

	// Users
	queries = append(queries, migQuery("create table users ("+
		"`user`  varchar(64) NOT NULL,"+
		"`name`  varchar(64) NOT NULL,"+
		"`email` varchar(128) DEFAULT NULL,"+
		"PRIMARY KEY (`user`)"+
		");"))

	// Roles
	queries = append(queries, migQuery("CREATE TABLE `roles` ("+
		"`workspace`   varchar(64)             NOT NULL,"+
		"`role`        varchar(64)             NOT NULL,"+
		"`name`        varchar(64)             NOT NULL,"+
		"`description` varchar(255) default '' not null,"+
		"PRIMARY KEY (`workspace`, `role`)"+
		");"))

	queries = append(queries, migQuery("CREATE TABLE `role_permissions` ("+
		"workspace  varchar(64)             NOT NULL,"+
		"role       varchar(64)             NOT NULL,"+
		"permission varchar(255)            NOT NULL,"+
		"resource   varchar(255) default '' NOT NULL,"+
		"allow      tinyint(1)   default 1  NOT NULL,"+
		"meta       varchar(255) default '' NOT NULL,"+
		"PRIMARY KEY (`workspace`, `role`, `permission`, `resource`)"+
		");"))
	queries = append(queries, migQuery("CREATE TABLE `user_roles` ("+
		"`workspace` varchar(64) NOT NULL,"+
		"`user`      varchar(64) NOT NULL,"+
		"`role`      varchar(64) NOT NULL,"+
		"PRIMARY KEY (`workspace`, `user`, `role`)"+
		");"))
	queries = append(queries, migQuery("create index role_users on `user_roles`(workspace, role);"))
	queries = append(queries, migQuery("CREATE TABLE `user_status` ("+
		"`workspace`     varchar(64) NOT NULL,"+
		"`user`          varchar(64) NOT NULL,"+
		"`state`         varchar(10) NOT NULL,"+
		"`extendedState` varchar(50) NOT NULL,"+
		"`expiry`        datetime             DEFAULT NULL,"+
		"`applied`       datetime    NOT NULL,"+
		"`id`            varchar(64) NOT NULL DEFAULT '',"+
		"`afterId`       varchar(64)          DEFAULT NULL,"+
		"`duration`      int(11)     NOT NULL DEFAULT 0,"+
		"`clearOnLogout` tinyint(1)  NOT NULL DEFAULT 0,"+
		"PRIMARY KEY (`workspace`, `user`, `id`)"+
		");"))

	queries = append(queries, migQuery("alter table `workspaces` "+
		"ADD `accessCondition` text null"+
		";"))

	queries = append(queries, migQuery("alter table `roles` "+
		"ADD `conditions` text null"+
		";"))

	queries = append(queries, migQuery("alter table `role_permissions` "+
		"ADD `options` text null"+
		";"))

	queries = append(queries, migQuery("CREATE TABLE `teams` ("+
		"`workspace`     varchar(64) NOT NULL,"+
		"`team`          varchar(64) NOT NULL,"+
		"`name`          varchar(64) NOT NULL,"+
		"`description` varchar(255) default '' not null,"+
		"PRIMARY KEY (`workspace`, `team`)"+
		");"))

	queries = append(queries, migQuery("CREATE TABLE `user_teams` ("+
		"`workspace` varchar(64) NOT NULL,"+
		"`user`      varchar(64) NOT NULL,"+
		"`team`      varchar(64) NOT NULL,"+
		"`level`      varchar(64) NOT NULL,"+ // member, manager, owner
		"PRIMARY KEY (`workspace`, `user`, `team`)"+
		");"))

	queries = append(queries, migQuery("CREATE TABLE `brands` ("+
		"`workspace`     varchar(64) NOT NULL,"+
		"`brand`          varchar(64) NOT NULL,"+
		"`name`          varchar(64) NOT NULL,"+
		"`description` varchar(255) default '' not null,"+
		"PRIMARY KEY (`workspace`, `brand`)"+
		");"))

	queries = append(queries, migQuery("ALTER TABLE `brands` ADD `website` varchar(255) NOT NULL DEFAULT '';"))

	queries = append(queries, migQuery("CREATE TABLE `departments` ("+
		"`workspace`     varchar(64) NOT NULL,"+
		"`department`          varchar(64) NOT NULL,"+
		"`name`          varchar(64) NOT NULL,"+
		"`description` varchar(255) default '' not null,"+
		"PRIMARY KEY (`workspace`, `department`)"+
		");"))

	queries = append(queries, migQuery("CREATE TABLE `channels` ("+
		"`workspace`     varchar(64) NOT NULL,"+
		"`channel`          varchar(64) NOT NULL,"+
		"`department`          varchar(64) NOT NULL,"+
		"`name`          varchar(64) NOT NULL,"+
		"`description` varchar(255) default '' not null,"+
		"PRIMARY KEY (`workspace`, `channel`)"+
		");"))

	queries = append(queries, migQuery("alter table `roles` ADD `lastUpdate` datetime default '';"))
	queries = append(queries, migQuery("alter table `workspace_memberships` ADD `lastUpdate` datetime default '';"))

	queries = append(queries, migQuery("CREATE TABLE `role_resources` ("+
		"`workspace`     varchar(64) NOT NULL,"+
		"`role`    			 varchar(64) NOT NULL,"+
		"`resource` 	   varchar(64) NOT NULL,"+
		"`resource_type` varchar(20) NOT NULL,"+ // brand,channel,department
		"PRIMARY KEY (`workspace`, `role`, `resource`)"+
		");"))

	queries = append(queries, migQuery("alter table `channels` ADD `maxLevel` int default 0;"))

	queries = append(queries, migQuery("CREATE TABLE `settings` ("+
		"`workspace` varchar(64) NOT NULL,"+
		"`vendor`    varchar(64) NOT NULL,"+
		"`app`       varchar(64) NULL,"+
		"`key`       varchar(64) NOT NULL,"+
		"`value`     text        NOT NULL,"+ // json
		"PRIMARY KEY (`workspace`, `vendor`, `app`, `key`)"+
		");"))

	queries = append(queries, migQuery("alter table `workspaces` ADD `oidcProvider` text null;"))

	queries = append(queries, migQuery("alter table `workspaces` ADD `emailDomainWhitelist` text null;"))

	queries = append(queries, migQuery("CREATE TABLE `distributors` ("+
		"`workspace`     varchar(64) NOT NULL,"+
		"`distributor`   varchar(64) NOT NULL,"+
		"`name`          varchar(64) NOT NULL,"+
		"`description` varchar(255) default '' not null,"+
		"PRIMARY KEY (`workspace`, `distributor`)"+
		");"))

	queries = append(queries, migQuery("CREATE TABLE `bpos` ("+
		"`workspace`     varchar(64) NOT NULL,"+
		"`bpo`           varchar(64) NOT NULL,"+
		"`name`          varchar(64) NOT NULL,"+
		"`description` varchar(255) default '' not null,"+
		"PRIMARY KEY (`workspace`, `bpo`)"+
		");"))

	queries = append(queries, migQuery("alter table `distributors` ADD `website_url` varchar(255) default '' not null;"))
	queries = append(queries, migQuery("alter table `distributors` ADD `logo_url` varchar(255) default '' not null;"))
	queries = append(queries, migQuery("alter table `bpos` ADD `website_url` varchar(255) default '' not null;"))
	queries = append(queries, migQuery("alter table `bpos` ADD `logo_url` varchar(255) default '' not null;"))

	queries = append(queries, migQuery("CREATE TABLE IF NOT EXISTS `bpo_managers` ("+
		"`workspace` varchar(64) NOT NULL,"+
		"`bpo`       varchar(64) NOT NULL,"+
		"`user`      varchar(64) NOT NULL,"+
		"PRIMARY KEY (`workspace`, `bpo`, `user`)"+
		");"))

	queries = append(queries, migQuery("CREATE TABLE IF NOT EXISTS `bpo_teams` ("+
		"`workspace` varchar(64) NOT NULL,"+
		"`bpo`       varchar(64) NOT NULL,"+
		"`team`      varchar(64) NOT NULL,"+
		"PRIMARY KEY (`workspace`, `bpo`, `team`)"+
		");"))

	queries = append(queries, migQuery("CREATE TABLE IF NOT EXISTS `bpo_roles` ("+
		"`workspace` varchar(64) NOT NULL,"+
		"`bpo`       varchar(64) NOT NULL,"+
		"`role`      varchar(64) NOT NULL,"+
		"PRIMARY KEY (`workspace`, `bpo`, `role`)"+
		");"))

	queries = append(queries, migQuery("CREATE TABLE `workspace_oidc_providers` ("+
		"`uuid`           varchar(64)  NOT NULL,"+
		"`workspace`      varchar(64)  NOT NULL,"+
		"`providerName`   varchar(120) NOT NULL,"+
		"`displayName`    varchar(255) NOT NULL DEFAULT '',"+
		"`clientID`       varchar(255) NOT NULL,"+
		"`clientSecret`   varchar(255) NULL,"+
		"`clientKeys`     text NULL,"+
		"`issuerURL`      varchar(255) NOT NULL,"+
		"PRIMARY KEY (`uuid`)"+
		");"))
	queries = append(queries, migQuery("CREATE INDEX `oidc_workspace` ON `workspace_oidc_providers`(`workspace`);"))

	queries = append(queries, migQuery("ALTER TABLE `workspace_oidc_providers` ADD `bpoID` varchar(64) NOT NULL DEFAULT '';"))

	queries = append(queries, migQuery("ALTER TABLE `workspace_oidc_providers` ADD `scimEnabled` tinyint(1) NOT NULL DEFAULT 0;"))
	queries = append(queries, migQuery("ALTER TABLE `workspace_oidc_providers` ADD `scimBearerToken` varchar(255) NOT NULL DEFAULT '';"))

	queries = append(queries, migQuery("ALTER TABLE `workspace_oidc_providers` ADD `scimSyncTeams` tinyint(1) NOT NULL DEFAULT 0;"))
	queries = append(queries, migQuery("ALTER TABLE `workspace_oidc_providers` ADD `scimSyncRoles` tinyint(1) NOT NULL DEFAULT 0;"))
	queries = append(queries, migQuery("ALTER TABLE `workspace_oidc_providers` ADD `scimAutoCreate` tinyint(1) NOT NULL DEFAULT 0;"))
	queries = append(queries, migQuery("ALTER TABLE `workspace_oidc_providers` ADD `scimDefaultGroupType` varchar(20) NOT NULL DEFAULT 'team';"))

	// SCIM Activity Log
	queries = append(queries, migQuery("CREATE TABLE `scim_activity_log` ("+
		"`id`           varchar(64)  NOT NULL,"+
		"`providerUUID` varchar(64)  NOT NULL,"+
		"`workspace`    varchar(64)  NOT NULL,"+
		"`timestamp`    datetime     NOT NULL DEFAULT CURRENT_TIMESTAMP,"+
		"`operation`    varchar(50)  NOT NULL,"+
		"`resource`     varchar(50)  NOT NULL,"+
		"`resourceID`   varchar(255) NOT NULL DEFAULT '',"+
		"`status`       varchar(20)  NOT NULL,"+
		"`detail`       text         NULL,"+
		"PRIMARY KEY (`id`)"+
		");"))
	queries = append(queries, migQuery("CREATE INDEX `scim_log_provider` ON `scim_activity_log`(`providerUUID`);"))
	queries = append(queries, migQuery("CREATE INDEX `scim_log_workspace` ON `scim_activity_log`(`workspace`);"))

	// Workspace Users (OIDC directory)
	queries = append(queries, migQuery("CREATE TABLE `workspace_users` ("+
		"`user_id`        varchar(64)  NOT NULL,"+
		"`workspace`      varchar(64)  NOT NULL,"+
		"`name`           varchar(64)  NULL,"+
		"`email`          varchar(128) NULL,"+
		"`oidc_provider`  varchar(64)  NOT NULL,"+
		"`scim_managed`   tinyint(1)   NOT NULL DEFAULT 0,"+
		"`auto_created`   tinyint(1)   NOT NULL DEFAULT 0,"+
		"`last_sync_time` datetime     NULL,"+
		"`created_at`     datetime     NOT NULL DEFAULT CURRENT_TIMESTAMP,"+
		"PRIMARY KEY (`user_id`)"+
		");"))
	queries = append(queries, migQuery("CREATE INDEX `wu_workspace` ON `workspace_users`(`workspace`);"))
	queries = append(queries, migQuery("CREATE INDEX `wu_provider` ON `workspace_users`(`oidc_provider`);"))
	queries = append(queries, migQuery("CREATE INDEX `wu_workspace_provider` ON `workspace_users`(`workspace`, `oidc_provider`);"))

	queries = append(queries, migQuery("ALTER TABLE `teams` ADD `scimManaged` tinyint(1) NOT NULL DEFAULT 0;"))
	queries = append(queries, migQuery("ALTER TABLE `roles` ADD `scimManaged` tinyint(1) NOT NULL DEFAULT 0;"))

	// Member approval queue
	queries = append(queries, migQuery("ALTER TABLE `workspace_memberships` ADD `source` varchar(20) NOT NULL DEFAULT '';"))
	queries = append(queries, migQuery("ALTER TABLE `workspaces` ADD `memberApprovalMode` varchar(10) NOT NULL DEFAULT 'auto';"))
	queries = append(queries, migQuery("ALTER TABLE `workspace_oidc_providers` ADD `autoAcceptMembers` tinyint(1) NOT NULL DEFAULT 0;"))
	queries = append(queries, migQuery("ALTER TABLE `workspaces` ADD `emailDomainApproval` text;"))

	// IP Groups
	queries = append(queries, migQuery("CREATE TABLE `ip_groups` ("+
		"`workspace`    varchar(64)  NOT NULL,"+
		"`ip_group`     varchar(64)  NOT NULL,"+
		"`name`         varchar(64)  NOT NULL,"+
		"`description`  varchar(255) NOT NULL DEFAULT '',"+
		"`source`       varchar(20)  NOT NULL DEFAULT 'manual',"+
		"`entries`      text         NULL,"+
		"`externalUrl`  varchar(512) NOT NULL DEFAULT '',"+
		"`jsonPath`     varchar(128) NOT NULL DEFAULT '',"+
		"`lastSynced`   datetime     NULL,"+
		"`entryCount`   int          NOT NULL DEFAULT 0,"+
		"PRIMARY KEY (`workspace`, `ip_group`)"+
		");"))

	queries = append(queries, migQuery("ALTER TABLE `workspace_oidc_providers` ADD `assumeMFA` tinyint(1) NOT NULL DEFAULT 0;"))
	queries = append(queries, migQuery("ALTER TABLE `workspace_oidc_providers` ADD `assumeVerified` tinyint(1) NOT NULL DEFAULT 0;"))
	queries = append(queries, migQuery("ALTER TABLE `workspace_oidc_providers` ADD `maxSessionAge` int NOT NULL DEFAULT 0;"))

	// Platform Applications
	queries = append(queries, migQuery("CREATE TABLE IF NOT EXISTS `platform_applications` ("+
		"`vendor_id`          varchar(64)  NOT NULL,"+
		"`app_id`             varchar(64)  NOT NULL,"+
		"`release_channel`    varchar(64)  NOT NULL DEFAULT '',"+
		"`signature_key`      varchar(255) NOT NULL DEFAULT '',"+
		"`endpoint`           varchar(512) NOT NULL,"+
		"`simple_app`         tinyint(1)   NOT NULL DEFAULT 0,"+
		"`framed`             tinyint(1)   NOT NULL DEFAULT 0,"+
		"`allow_scripts`      tinyint(1)   NOT NULL DEFAULT 0,"+
		"`cookie_passthrough` text         NULL,"+
		"`globally_available` tinyint(1)   NOT NULL DEFAULT 0,"+
		"PRIMARY KEY (`vendor_id`, `app_id`, `release_channel`)"+
		");"))

	// Platform Vendors
	queries = append(queries, migQuery("CREATE TABLE IF NOT EXISTS `platform_vendors` ("+
		"`vendor_id`    varchar(64)  NOT NULL,"+
		"`name`         varchar(120) NOT NULL DEFAULT '',"+
		"`description`  varchar(255) NOT NULL DEFAULT '',"+
		"`logo_url`     varchar(512) NOT NULL DEFAULT '',"+
		"`icon`         varchar(64)  NOT NULL DEFAULT '',"+
		"`discovery`    varchar(512) NOT NULL DEFAULT '',"+
		"PRIMARY KEY (`vendor_id`)"+
		");"))

	// Workspace Applications (replaces JSON installedApplications column on workspaces)
	queries = append(queries, migQuery("CREATE TABLE IF NOT EXISTS `workspace_applications` ("+
		"`workspace_uuid`  varchar(64) NOT NULL,"+
		"`vendor_id`       varchar(64) NOT NULL,"+
		"`app_id`          varchar(64) NOT NULL,"+
		"`release_channel` varchar(64) NOT NULL DEFAULT '',"+
		"PRIMARY KEY (`workspace_uuid`, `vendor_id`, `app_id`)"+
		");"))

	queries = append(queries, migQuery("ALTER TABLE `platform_applications` ADD `allowed_workspaces` text NOT NULL DEFAULT '';"))
	queries = append(queries, migQuery("ALTER TABLE `platform_applications` ADD `workspace_available` tinyint(1) NOT NULL DEFAULT 0;"))

	queries = append(queries, migQuery("ALTER TABLE `platform_applications` ADD `api_endpoint` varchar(512) NOT NULL DEFAULT '';"))
	queries = append(queries, migQuery("ALTER TABLE `platform_applications` ADD `mcp_endpoint` varchar(512) NOT NULL DEFAULT '';"))

	queries = append(queries, migQuery("ALTER TABLE `platform_vendors` ADD `discovery_token` varchar(512) NOT NULL DEFAULT '';"))
	queries = append(queries, migQuery("ALTER TABLE `platform_applications` ADD `discovered` tinyint(1) NOT NULL DEFAULT 0;"))

	queries = append(queries, migQuery("ALTER TABLE `platform_applications` ADD `system_app` tinyint(1) NOT NULL DEFAULT 0;"))
	queries = append(queries, migQuery("ALTER TABLE `platform_applications` ADD `allowed_users` text NOT NULL DEFAULT '';"))

	queries = append(queries, migQuery("ALTER TABLE `platform_applications` ADD `provide_blueprints` tinyint(1) NOT NULL DEFAULT 0;"))

	// App Activation State
	queries = append(queries, migQuery("CREATE TABLE IF NOT EXISTS `app_activation_state` ("+
		"`workspace` varchar(64) NOT NULL,"+
		"`user`      varchar(64) NOT NULL DEFAULT '',"+
		"`vendor`    varchar(64) NOT NULL,"+
		"`app`       varchar(64) NOT NULL,"+
		"`step_id`   varchar(64) NOT NULL,"+
		"`completed_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,"+
		"PRIMARY KEY (`workspace`, `user`, `vendor`, `app`, `step_id`)"+
		");"))

	// Vendor Connections
	queries = append(queries, migQuery("CREATE TABLE IF NOT EXISTS `vendor_connections` ("+
		"`workspace`     varchar(64)  NOT NULL,"+
		"`user`          varchar(64)  NOT NULL DEFAULT '',"+
		"`vendor_id`     varchar(64)  NOT NULL,"+
		"`provider`      varchar(64)  NOT NULL,"+
		"`external_id`   varchar(255) NOT NULL,"+
		"`external_name` varchar(255) NOT NULL DEFAULT '',"+
		"`access_token`  text         NOT NULL,"+
		"`refresh_token` text         NOT NULL,"+
		"`token_type`    varchar(32)  NOT NULL DEFAULT '',"+
		"`scopes`        text         NOT NULL,"+
		"`expires_at`    bigint       NOT NULL DEFAULT 0,"+
		"`linked_by`     varchar(64)  NOT NULL DEFAULT '',"+
		"`created_at`    bigint       NOT NULL DEFAULT 0,"+
		"`updated_at`    bigint       NOT NULL DEFAULT 0,"+
		"PRIMARY KEY (`workspace`, `user`, `vendor_id`, `provider`)"+
		");"))
	queries = append(queries, migQuery("CREATE INDEX `vendor_connections_external` ON `vendor_connections` (`workspace`, `vendor_id`, `provider`, `external_id`);"))

	// Vendor Connections (v2 — several accounts per provider, each serving
	// brands). The key gains `account`, so the rows move to a new table.
	queries = append(queries, migQuery("ALTER TABLE `vendor_connections` RENAME TO `vendor_connections_v1`;"))
	queries = append(queries, migQuery("CREATE TABLE IF NOT EXISTS `vendor_connections` ("+
		"`workspace`     varchar(64)  NOT NULL,"+
		"`user`          varchar(64)  NOT NULL DEFAULT '',"+
		"`vendor_id`     varchar(64)  NOT NULL,"+
		"`provider`      varchar(64)  NOT NULL,"+
		"`account`       varchar(191) NOT NULL DEFAULT '',"+
		"`brands`        text         NOT NULL,"+
		"`external_id`   varchar(255) NOT NULL,"+
		"`external_name` varchar(255) NOT NULL DEFAULT '',"+
		"`access_token`  text         NOT NULL,"+
		"`refresh_token` text         NOT NULL,"+
		"`token_type`    varchar(32)  NOT NULL DEFAULT '',"+
		"`scopes`        text         NOT NULL,"+
		"`expires_at`    bigint       NOT NULL DEFAULT 0,"+
		"`linked_by`     varchar(64)  NOT NULL DEFAULT '',"+
		"`created_at`    bigint       NOT NULL DEFAULT 0,"+
		"`updated_at`    bigint       NOT NULL DEFAULT 0,"+
		"PRIMARY KEY (`workspace`, `user`, `vendor_id`, `provider`, `account`)"+
		");"))
	queries = append(queries, migQuery("INSERT INTO `vendor_connections` (`workspace`,`user`,`vendor_id`,`provider`,`account`,`brands`,`external_id`,`external_name`,`access_token`,`refresh_token`,`token_type`,`scopes`,`expires_at`,`linked_by`,`created_at`,`updated_at`) "+
		"SELECT `workspace`,`user`,`vendor_id`,`provider`,'','',`external_id`,`external_name`,`access_token`,`refresh_token`,`token_type`,`scopes`,`expires_at`,`linked_by`,`created_at`,`updated_at` FROM `vendor_connections_v1`;"))
	// An account is for one brand.
	queries = append(queries, migQuery("ALTER TABLE `vendor_connections` RENAME COLUMN `brands` TO `brand`;"))

	// Blueprints (v2 — composite key: vendor_id, app_id, blueprint_id)
	queries = append(queries, migQuery("DROP TABLE IF EXISTS `blueprints`"))
	queries = append(queries, migQuery("CREATE TABLE IF NOT EXISTS `blueprints` ("+
		"`vendor_id`      varchar(64)  NOT NULL,"+
		"`app_id`         varchar(64)  NOT NULL,"+
		"`blueprint_id`   varchar(128) NOT NULL,"+
		"`name`           varchar(255) NOT NULL,"+
		"`description`    text         NOT NULL DEFAULT '',"+
		"`icon`           varchar(64)  NOT NULL DEFAULT '',"+
		"`latest_version` varchar(64)  NOT NULL DEFAULT '',"+
		"`source_url`     text         NOT NULL DEFAULT '',"+
		"`created_at`     datetime     NOT NULL DEFAULT CURRENT_TIMESTAMP,"+
		"`updated_at`     datetime     NOT NULL DEFAULT CURRENT_TIMESTAMP,"+
		"PRIMARY KEY (`vendor_id`, `app_id`, `blueprint_id`)"+
		");"))

	queries = append(queries, migQuery("DROP TABLE IF EXISTS `blueprint_versions`"))
	queries = append(queries, migQuery("CREATE TABLE IF NOT EXISTS `blueprint_versions` ("+
		"`vendor_id`    varchar(64)  NOT NULL,"+
		"`app_id`       varchar(64)  NOT NULL,"+
		"`blueprint_id` varchar(128) NOT NULL,"+
		"`version`      varchar(64)  NOT NULL,"+
		"`definition`   text         NOT NULL,"+
		"`content_hash` varchar(64)  NOT NULL,"+
		"`created_at`   datetime     NOT NULL DEFAULT CURRENT_TIMESTAMP,"+
		"PRIMARY KEY (`vendor_id`, `app_id`, `blueprint_id`, `version`)"+
		");"))

	queries = append(queries, migQuery("DROP TABLE IF EXISTS `workspace_blueprints`"))
	queries = append(queries, migQuery("CREATE TABLE IF NOT EXISTS `workspace_blueprints` ("+
		"`workspace_uuid`    varchar(64)  NOT NULL,"+
		"`vendor_id`         varchar(64)  NOT NULL,"+
		"`app_id`            varchar(64)  NOT NULL,"+
		"`blueprint_id`      varchar(128) NOT NULL,"+
		"`subscribed_version` varchar(64)  NOT NULL DEFAULT '',"+
		"`status`            varchar(32)  NOT NULL DEFAULT 'active',"+
		"`subscribed_at`     datetime     NOT NULL DEFAULT CURRENT_TIMESTAMP,"+
		"PRIMARY KEY (`workspace_uuid`, `vendor_id`, `app_id`, `blueprint_id`)"+
		");"))

	queries = append(queries, migQuery("DROP TABLE IF EXISTS `workspace_blueprint_resources`"))
	queries = append(queries, migQuery("CREATE TABLE IF NOT EXISTS `workspace_blueprint_resources` ("+
		"`workspace_uuid` varchar(64)  NOT NULL,"+
		"`vendor_id`      varchar(64)  NOT NULL,"+
		"`app_id`         varchar(64)  NOT NULL,"+
		"`blueprint_id`   varchar(128) NOT NULL,"+
		"`resource_type`  varchar(32)  NOT NULL,"+
		"`resource_key`   varchar(255) NOT NULL,"+
		"`desired_value`  text         NOT NULL DEFAULT '',"+
		"`applied_value`  text         NOT NULL DEFAULT '',"+
		"`status`         varchar(32)  NOT NULL DEFAULT 'pending',"+
		"`last_synced_at` datetime     NOT NULL DEFAULT CURRENT_TIMESTAMP,"+
		"PRIMARY KEY (`workspace_uuid`, `vendor_id`, `app_id`, `blueprint_id`, `resource_type`, `resource_key`)"+
		");"))

	// Service Providers
	queries = append(queries, migQuery("CREATE TABLE IF NOT EXISTS `service_providers` ("+
		"`workspace`        varchar(64)                           not null,"+
		"`service_id`       varchar(64)                           not null,"+
		"`service_provider` varchar(255)                          not null,"+
		"`name`             varchar(255) default ''               not null,"+
		"`description`      text         default ''               not null,"+
		"`labels`           text         default ''               not null,"+
		"`state`            varchar(20)  default 'active'         not null,"+
		"`user_access`      tinyint(1)   default 0                not null,"+
		"`token`            varchar(128) default ''               not null,"+
		"`created_at`       datetime     default CURRENT_TIMESTAMP not null,"+
		"PRIMARY KEY (`workspace`, `service_id`)"+
		");"))
	queries = append(queries, migQuery("create index sp_workspace_provider on service_providers(workspace, service_provider);"))

	queries = append(queries, migQuery("ALTER TABLE `roles` ADD `blueprint_key` varchar(255) NOT NULL DEFAULT '';"))

	queries = append(queries, migQuery("ALTER TABLE `departments` ADD `status` varchar(20) NOT NULL DEFAULT 'active';"))
	queries = append(queries, migQuery("ALTER TABLE `channels` ADD `status` varchar(20) NOT NULL DEFAULT 'active';"))

	queries = append(queries, migQuery("CREATE TABLE `scheduled_task_run_groups` (`task_key` varchar(64) NOT NULL PRIMARY KEY);"))
	queries = append(queries, migQuery("CREATE TABLE `scheduled_task_runs` ("+
		"`task_key` varchar(64) NOT NULL,"+
		"`run_id` varchar(160) NOT NULL,"+
		"`finished_at` bigint NOT NULL,"+
		"`value` longtext NOT NULL,"+
		"PRIMARY KEY (`task_key`, `run_id`)"+
		");"))
	queries = append(queries, migQuery("CREATE INDEX task_run_retention_idx ON scheduled_task_runs(finished_at);"))

	// Vendor Members
	queries = append(queries, migQuery("CREATE TABLE IF NOT EXISTS `vendor_members` ("+
		"`vendor_id` varchar(64) NOT NULL,"+
		"`user`      varchar(64) NOT NULL,"+
		"`is_admin`  tinyint(1)  NOT NULL DEFAULT 0,"+
		"`added_by`  varchar(64) NOT NULL DEFAULT '',"+
		"`since`     datetime    NOT NULL DEFAULT CURRENT_TIMESTAMP,"+
		"PRIMARY KEY (`vendor_id`, `user`)"+
		");"))
	queries = append(queries, migQuery("CREATE INDEX vendor_members_user ON `vendor_members`(`user`);"))
	queries = append(queries, migQuery("ALTER TABLE `vendor_members` ADD `is_owner` tinyint(1) NOT NULL DEFAULT 0;"))
	queries = append(queries, migQuery("ALTER TABLE `platform_vendors` ADD `system_vendor` tinyint(1) NOT NULL DEFAULT 0;"))
	queries = append(queries, migQuery("ALTER TABLE `platform_applications` ADD `status` varchar(20) NOT NULL DEFAULT '';"))
	queries = append(queries, migQuery("CREATE TABLE IF NOT EXISTS `gateway_credentials` ("+
		"`id` varchar(22) NOT NULL PRIMARY KEY,"+
		"`vendor_id` varchar(64) NOT NULL,"+
		"`app_id` varchar(64) NOT NULL,"+
		"`name` varchar(128) NOT NULL,"+
		"`prefix` varchar(26) NOT NULL,"+
		"`created_by` varchar(255) NOT NULL,"+
		"`created_at` bigint NOT NULL,"+
		"`expires_at` bigint NOT NULL DEFAULT 0,"+
		"`revoked_at` bigint NOT NULL DEFAULT 0,"+
		"`replaced_by` varchar(22) NOT NULL DEFAULT '',"+
		"`token_hash` varchar(64) NOT NULL"+
		");"))
	queries = append(queries, migQuery("CREATE INDEX gateway_credentials_app ON `gateway_credentials` (`vendor_id`,`app_id`);"))
	queries = append(queries, migQuery("CREATE TABLE IF NOT EXISTS `gateway_source_ips` ("+
		"`id` varchar(22) NOT NULL PRIMARY KEY,"+
		"`scope` varchar(10) NOT NULL,"+
		"`vendor_id` varchar(64) NOT NULL DEFAULT '',"+
		"`app_id` varchar(64) NOT NULL DEFAULT '',"+
		"`network` varchar(64) NOT NULL,"+
		"`description` varchar(255) NOT NULL DEFAULT '',"+
		"`created_by` varchar(255) NOT NULL,"+
		"`created_at` bigint NOT NULL"+
		");"))
	queries = append(queries, migQuery("CREATE INDEX gateway_source_ips_scope ON `gateway_source_ips` (`scope`,`vendor_id`,`app_id`);"))
	queries = append(queries, migQuery("CREATE TABLE IF NOT EXISTS `app_listings` ("+
		"`vendor_id` varchar(64) NOT NULL,"+
		"`app_id` varchar(64) NOT NULL,"+
		"`data` mediumtext NOT NULL,"+
		"`updated_by` varchar(255) NOT NULL DEFAULT '',"+
		"`updated_at` bigint NOT NULL DEFAULT 0,"+
		"PRIMARY KEY (`vendor_id`,`app_id`)"+
		");"))
	queries = append(queries, migQuery("CREATE TABLE IF NOT EXISTS `app_versions` ("+
		"`vendor_id` varchar(64) NOT NULL,"+
		"`app_id` varchar(64) NOT NULL,"+
		"`release_channel` varchar(64) NOT NULL DEFAULT '',"+
		"`version` varchar(64) NOT NULL,"+
		"`commit_hash` varchar(64) NOT NULL DEFAULT '',"+
		"`build_time` varchar(64) NOT NULL DEFAULT '',"+
		"`first_seen` bigint NOT NULL,"+
		"`last_seen` bigint NOT NULL,"+
		"PRIMARY KEY (`vendor_id`,`app_id`,`release_channel`,`version`)"+
		");"))
	queries = append(queries, migQuery("CREATE TABLE IF NOT EXISTS `app_releases` ("+
		"`vendor_id` varchar(64) NOT NULL,"+
		"`app_id` varchar(64) NOT NULL,"+
		"`version` varchar(64) NOT NULL,"+
		"`notes` text NOT NULL,"+
		"`updated_by` varchar(255) NOT NULL DEFAULT '',"+
		"`updated_at` bigint NOT NULL DEFAULT 0,"+
		"PRIMARY KEY (`vendor_id`,`app_id`,`version`)"+
		");"))
	queries = append(queries, migQuery("CREATE TABLE IF NOT EXISTS `app_listing_assets` ("+
		"`vendor_id` varchar(64) NOT NULL,"+
		"`app_id` varchar(64) NOT NULL,"+
		"`name` varchar(100) NOT NULL,"+
		"`content_type` varchar(64) NOT NULL,"+
		"`data` mediumblob NOT NULL,"+
		"`updated_at` bigint NOT NULL DEFAULT 0,"+
		"PRIMARY KEY (`vendor_id`,`app_id`,`name`)"+
		");"))
	queries = append(queries, migQuery("CREATE TABLE IF NOT EXISTS `vendor_app_order` ("+
		"`vendor_id` varchar(64) NOT NULL,"+
		"`app_ids` text NOT NULL,"+
		"`updated_by` varchar(255) NOT NULL DEFAULT '',"+
		"`updated_at` bigint NOT NULL DEFAULT 0,"+
		"PRIMARY KEY (`vendor_id`)"+
		");"))
	queries = append(queries, migQuery("ALTER TABLE `workspace_oidc_providers` ADD `refreshSessions` tinyint(1) NOT NULL DEFAULT 0;"))
	queries = append(queries, migQuery("ALTER TABLE `brands` ADD `icon` varchar(64) NOT NULL DEFAULT '';"))
	queries = append(queries, migQuery("ALTER TABLE `departments` ADD `icon` varchar(64) NOT NULL DEFAULT '';"))
	queries = append(queries, migQuery("ALTER TABLE `channels` ADD `icon` varchar(64) NOT NULL DEFAULT '';"))
	queries = append(queries, migQuery("ALTER TABLE `distributors` ADD `icon` varchar(64) NOT NULL DEFAULT '';"))
	queries = append(queries, migQuery("ALTER TABLE `bpos` ADD `icon` varchar(64) NOT NULL DEFAULT '';"))
	queries = append(queries, migQuery("CREATE TABLE IF NOT EXISTS `api_accounts` ("+
		"`id` varchar(36) NOT NULL PRIMARY KEY,"+
		"`workspace` varchar(64) NOT NULL,"+
		"`name` varchar(150) NOT NULL,"+
		"`revision` int NOT NULL,"+
		"`policy` text NOT NULL"+
		");"))
	queries = append(queries, migQuery("CREATE INDEX api_accounts_workspace ON `api_accounts` (`workspace`);"))
	queries = append(queries, migQuery("CREATE TABLE IF NOT EXISTS `api_credentials` ("+
		"`id` varchar(36) NOT NULL PRIMARY KEY,"+
		"`account_id` varchar(36) NOT NULL,"+
		"`name` varchar(150) NOT NULL,"+
		"`kind` varchar(20) NOT NULL,"+
		"`digest` varchar(64) NOT NULL,"+
		"`revoked` tinyint(1) NOT NULL DEFAULT 0"+
		");"))
	queries = append(queries, migQuery("CREATE UNIQUE INDEX api_credentials_digest ON `api_credentials` (`digest`);"))
	queries = append(queries, migQuery("CREATE INDEX api_credentials_account_id ON `api_credentials` (`account_id`);"))
	queries = append(queries, migQuery("CREATE TABLE IF NOT EXISTS `api_definitions` ("+
		"`vendor_id` varchar(64) NOT NULL,"+
		"`app_id` varchar(64) NOT NULL,"+
		"`generation` bigint NOT NULL,"+
		"`digest` varchar(64) NOT NULL,"+
		"`updated_at` bigint NOT NULL DEFAULT 0,"+
		"PRIMARY KEY (`vendor_id`,`app_id`)"+
		");"))
	queries = append(queries, migQuery("CREATE TABLE IF NOT EXISTS `api_versions` ("+
		"`vendor_id` varchar(64) NOT NULL,"+
		"`app_id` varchar(64) NOT NULL,"+
		"`version` varchar(16) NOT NULL,"+
		"`cut` varchar(10) NOT NULL,"+
		"`digest` varchar(64) NOT NULL,"+
		"`announced` varchar(10) NOT NULL DEFAULT '',"+
		"`retires` varchar(10) NOT NULL DEFAULT '',"+
		"PRIMARY KEY (`vendor_id`,`app_id`,`version`)"+
		");"))
	queries = append(queries, migQuery("CREATE TABLE IF NOT EXISTS `api_version_pins` ("+
		"`account_id` varchar(36) NOT NULL,"+
		"`vendor_id` varchar(64) NOT NULL,"+
		"`app_id` varchar(64) NOT NULL,"+
		"`version` varchar(16) NOT NULL,"+
		"`pinned_at` bigint NOT NULL,"+
		"PRIMARY KEY (`account_id`,`vendor_id`,`app_id`)"+
		");"))
	queries = append(queries, migQuery("CREATE INDEX api_version_pins_app ON `api_version_pins` (`vendor_id`,`app_id`);"))
	queries = append(queries, migQuery("CREATE TABLE IF NOT EXISTS `api_transformers` ("+
		"`vendor_id` varchar(64) NOT NULL,"+
		"`app_id` varchar(64) NOT NULL,"+
		"`sha256` varchar(64) NOT NULL,"+
		"`size` bigint NOT NULL,"+
		"`state` varchar(16) NOT NULL,"+
		"`submitted_at` bigint NOT NULL,"+
		"`decided_by` varchar(255) NOT NULL DEFAULT '',"+
		"`decided_at` bigint NOT NULL DEFAULT 0,"+
		"PRIMARY KEY (`vendor_id`,`app_id`,`sha256`)"+
		");"))
	queries = append(queries, migQuery("CREATE INDEX api_transformers_state ON `api_transformers` (`state`);"))
	queries = append(queries, migQuery("CREATE TABLE IF NOT EXISTS `api_flags` ("+
		"`id` varchar(32) NOT NULL PRIMARY KEY,"+
		"`vendor_id` varchar(64) NOT NULL,"+
		"`app_id` varchar(64) NOT NULL,"+
		"`kind` varchar(16) NOT NULL,"+
		"`value` varchar(64) NOT NULL,"+
		"`workspace` varchar(64) NOT NULL DEFAULT '',"+
		"`account` varchar(36) NOT NULL DEFAULT '',"+
		"`level` varchar(16) NOT NULL,"+
		"`reason` varchar(255) NOT NULL DEFAULT '',"+
		"`created` bigint NOT NULL,"+
		"`until` bigint NOT NULL,"+
		"`lifted_by` varchar(255) NOT NULL DEFAULT '',"+
		"`lifted_at` bigint NOT NULL DEFAULT 0"+
		");"))
	queries = append(queries, migQuery("CREATE INDEX api_flags_app ON `api_flags` (`vendor_id`,`app_id`,`until`);"))
	queries = append(queries, migQuery("CREATE INDEX api_flags_until ON `api_flags` (`until`);"))
	queries = append(queries, migQuery("ALTER TABLE `api_credentials` ADD `sandbox` tinyint(1) NOT NULL DEFAULT 0;"))
	return queries
}
