package plugin

import (
	"github.com/golangci/plugin-module-register/register"
	"github.com/brahmlower/recvgroup/recvgroup"
	"golang.org/x/tools/go/analysis"
)

func init() {
	register.Plugin("recvgroup", func(conf any) (register.LinterPlugin, error) {
		cfg, err := register.DecodeSettings[recvgroup.Config](conf)
		if err != nil {
			return nil, err
		}

		return &plugin{cfg: cfg}, nil
	})
}

type plugin struct {
	cfg recvgroup.Config
}

func (p *plugin) BuildAnalyzers() ([]*analysis.Analyzer, error) {
	return []*analysis.Analyzer{recvgroup.NewAnalyzer(p.cfg)}, nil
}

func (*plugin) GetLoadMode() string {
	return register.LoadModeSyntax
}
