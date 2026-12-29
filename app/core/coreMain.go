package core

import (
	"clonopher/app/providers"
	"clonopher/internal"
	"context"
	"time"
)

func (p *Payload) Serve() (string, error) {
	var releventClassifiers *releventCls

	run := func() (bool, error) {
		p.AddIteration()

		var submitted, explored bool
		p.Dir.Mu.RLock()
		submitted = p.Dir.Submited
		explored = p.Dir.Explored
		p.Dir.Mu.RUnlock()

		if submitted && !explored {
			p.SetState(PayloadStateExploring)
			err := p.Dir.Explore()
			if err != nil {
				return false, err
			}
		}

		p.Dir.Mu.RLock()
		if p.Dir.Info == nil {
			p.Dir.Mu.RUnlock()
			p.SetState(PayloadStateInferring)
			err := p.Dir.InferDirInfo(p.Providers.LlmProvider, p.Providers.LlmModel, p.inferSystemPrompt())
			if err != nil {
				return false, err
			}
		} else {
			p.Dir.Mu.RUnlock()
		}

		req := providers.JevRequest{
			Provider:  p.Providers.JevProvider,
			Questions: map[string]providers.JevQuestion{},
			Model:     p.Providers.JevModel,
		}

		var err error
		if releventClassifiers == nil {
			p.SetState(PayloadStateSelectingClassifiers)
			releventClassifiers, err = p.SelectRelevantClassifiers(&ExistingCls)
			if err != nil {
				return false, err
			}
			p.Classifiers = releventClassifiers
			p.LogRelevents(releventClassifiers)
		}

		p.SetState(PayloadStateClassifying)
		actions, err := p.Classify(&req, releventClassifiers)
		if err != nil || actions == nil {
			return false, err
		}

		p.SetState(PayloadStateModifying)

		reserve, err := actions.Current.Run(p)
		if err != nil {
			return false, err
		}
		p.ShiftAction(actions.Current.Body().Type)
		return reserve, nil
	}

	reserve, err := run()
	if err != nil {
		p.SetState(PayloadStateFailed)
		return "", err
	}
	for reserve {
		reserve, err = run()
		if err != nil {
			p.SetState(PayloadStateFailed)
			return "", err
		}
	}

	p.SetState(PayloadStateCompleted)
	return p.Dir.Path, nil
}

func (p *Payload) Classify(req *providers.JevRequest, classifiers *releventCls) (*Actions, error) {
	actions := Actions{
		PerType: make(map[internal.ActionType]float64),
		All:     make(map[*Action]float64),
	}

	for _, cl := range *classifiers {
		err := cl.Cls.Apply(p, req)
		if err != nil {
			return nil, err
		}
	}

	sctx, cancel := context.WithTimeout(context.Background(), 600*time.Second)
	defer cancel()

	req.State = p.GetState()
	resp, err := req.ComparedSend(sctx)
	if err != nil {
		return nil, err
	}

	for _, cl := range *classifiers {
		err := cl.Cls.Resolve(p, &actions, resp, cl.Power)
		if err != nil {
			return nil, err
		}
	}

	actions.GetWinningAction()
	return &actions, nil
}
