package app

import (
	"clonopher/app/burrow"
	"clonopher/app/config"
	"clonopher/app/core"
	"clonopher/internal"
	"clonopher/internal/loggy"
	"strings"
	"unicode"
)

func ParseRoots(roots string) error {
	if roots != "" {
		res := map[string]string{}

		for pair := range strings.SplitSeq(roots, ",") {
			pair = strings.TrimSpace(pair)
			root := strings.SplitN(pair, ":", 2)
			if len(root) != 2 {
				return loggy.Say("uncorrect format for roots!")
			}
			key := strings.TrimSpace(root[0])
			val := strings.TrimSpace(root[1])
			if key == "" || val == "" {
				continue
			}
			res[key] = val
		}

		for key, val := range res {
			ok, err := internal.IsDir(val)
			if ok {
				config.Default.App.Roots[key] = val
			} else {
				if err != nil {
					return err
				}
				return loggy.Sayf("path <%v> is not defined or accessible!", val)
			}
		}
	}

	for root, path := range config.Default.App.Roots {
		_, err := burrow.NewRoot(root, path)
		if err != nil {
			return err
		}
	}
	return nil
}

func ParseSources(sources, infos, root, actionPolicy string) ([]*core.Payload, error) {
	if strings.TrimSpace(sources) == "" {
		return nil, nil
	}

	srcGroups, err := parseSourceGroups(sources)
	if err != nil {
		return nil, err
	}

	var infList []string

	if strings.TrimSpace(infos) != "" {
		infList = strings.Split(infos, ",")

		for i := range infList {
			infList[i] = strings.TrimSpace(infList[i])

			if infList[i] == "-" {
				infList[i] = ""
			}
		}
	}

	if len(infList) > 1 && len(infList) != len(srcGroups) {
		return nil, loggy.Sayf(
			"sources & infos do not pair on count: %d sources, %d infos",
			len(srcGroups), len(infList),
		)
	}

	var res []*core.Payload

	for i, group := range srcGroups {
		info := ""
		if len(infList) == 1 {
			info = infList[0]
		} else if len(infList) > 1 {
			info = infList[i]
		}

		p, err := AssembleInput(group, info, root, actionPolicy)
		if err != nil {
			return nil, err
		}
		res = append(res, p)
	}
	return res, nil
}

func AssembleInput(group []string, info, root, actionPolicy string) (*core.Payload, error) {
	var sources = []string{}
	for _, path := range group {
		ok, err := internal.IsFile(path)
		if !ok {
			if err != nil {
				return nil, err
			}
			srcs, err := core.SelectFilesByPath(path)
			if err != nil {
				return nil, err
			}
			sources = append(sources, srcs...)
		} else {
			sources = append(sources, path)
		}
	}

	p, err := core.PayloadInput{
		Head:         root,
		Description:  info,
		Assets:       sources,
		ActionPolicy: actionPolicy,
	}.Generate()

	if err != nil {
		return nil, err
	}
	return p, nil
}

func parseSourceGroups(sources string) ([][]string, error) {
	var (
		groups     [][]string
		group      []string
		current    strings.Builder
		inGroup    bool
		afterGroup bool
	)

	for _, char := range sources {
		switch char {
		case '(':
			if inGroup || afterGroup || strings.TrimSpace(current.String()) != "" {
				return nil, loggy.Say("invalid source group")
			}

			current.Reset()
			group = make([]string, 0, 2)
			inGroup = true

		case ')':
			if !inGroup {
				return nil, loggy.Say("unexpected closing parenthesis")
			}

			path := strings.TrimSpace(current.String())
			if path == "" {
				return nil, loggy.Say("empty source path in group")
			}

			group = append(group, path)
			groups = append(groups, group)

			group = nil
			current.Reset()
			inGroup = false
			afterGroup = true

		case ',':
			if inGroup {
				path := strings.TrimSpace(current.String())
				if path == "" {
					return nil, loggy.Say("empty source path in group")
				}

				group = append(group, path)
				current.Reset()
				continue
			}

			if afterGroup {
				afterGroup = false
				current.Reset()
				continue
			}

			path := strings.TrimSpace(current.String())
			if path == "" {
				return nil, loggy.Say("empty source path")
			}

			groups = append(groups, []string{path})
			current.Reset()

		default:
			if afterGroup {
				if unicode.IsSpace(char) {
					continue
				}

				return nil, loggy.Say("missing comma after source group")
			}

			current.WriteRune(char)
		}
	}

	if inGroup {
		return nil, loggy.Say("unclosed source group")
	}

	if afterGroup {
		return groups, nil
	}

	path := strings.TrimSpace(current.String())
	if path == "" {
		return nil, loggy.Say("empty source path")
	}

	groups = append(groups, []string{path})

	return groups, nil
}
