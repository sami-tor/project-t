-- +migrate Down
DROP TABLE IF EXISTS cluster_membership;
DROP TABLE IF EXISTS clusters;
DROP TABLE IF EXISTS proposed_edges;
DROP TABLE IF EXISTS edges;
DROP TABLE IF EXISTS entities;
