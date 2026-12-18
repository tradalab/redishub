package svc

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/tradalab/scorix/fault"

	"github.com/tradalab/rdms/internal/model"
)

const (
	CredentialShared  = "shared"
	CredentialPerUser = "per_user"

	CodeCredentialsRequired = "credentials_required"
)

func PerUser(c *model.Connection) bool {
	return c.CredentialMode == CredentialPerUser
}

func (s *ServiceContext) Dial(ctx context.Context, conn *model.Connection, dbIdx int) (*Client, error) {
	var err error
	var sshCfg *model.Ssh
	if conn.SshEnable > 0 && conn.SshID != "" {
		if sshCfg, err = s.SshModel.FindOne(ctx, conn.SshID); err != nil {
			return nil, fmt.Errorf("ssh config %s: %w", conn.SshID, err)
		}
	}
	var proxyCfg *model.Proxy
	if conn.ProxyEnable > 0 && conn.ProxyID != "" {
		if proxyCfg, err = s.ProxyModel.FindOne(ctx, conn.ProxyID); err != nil {
			return nil, fmt.Errorf("proxy config %s: %w", conn.ProxyID, err)
		}
	}
	var tlsCfg *model.Tls
	if conn.TlsEnable > 0 && conn.TlsID != "" {
		if tlsCfg, err = s.TlsModel.FindOne(ctx, conn.TlsID); err != nil {
			return nil, fmt.Errorf("tls config %s: %w", conn.TlsID, err)
		}
	}
	return s.Open(ctx, conn, sshCfg, proxyCfg, tlsCfg, dbIdx)
}

func (s *ServiceContext) Open(ctx context.Context, conn *model.Connection, sshCfg *model.Ssh, proxyCfg *model.Proxy, tlsCfg *model.Tls, dbIdx int) (*Client, error) {
	s.Watch(ctx)
	owner := CallerKey(ctx)
	if !PerUser(conn) {
		return s.RedisManager.AddHeldBy(owner, conn, sshCfg, proxyCfg, tlsCfg, dbIdx)
	}
	cred, err := s.ConnectionCredentialModel.FindFor(ctx, conn.ID, owner)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fault.Errorf(CodeCredentialsRequired, "connection %s signs in to Redis as each person; save your own username and password first", conn.Name).With("connection_id", conn.ID)
	}
	if err != nil {
		return nil, err
	}
	mine := *conn
	mine.Username, mine.Password = cred.Username, cred.Password
	if cred.UpdatedAt.After(mine.UpdatedAt) {
		mine.UpdatedAt = cred.UpdatedAt
	}
	return s.RedisManager.AddAs(owner, &mine, sshCfg, proxyCfg, tlsCfg, dbIdx)
}
