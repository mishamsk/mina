package httpapi

import (
	"context"
	"github.com/mishamsk/mina/internal/httpapi/openapi"
	"github.com/mishamsk/mina/internal/services/shell"
)

func shellNotices(ns []shell.Notice) []openapi.ShellNotice {
	result := make([]openapi.ShellNotice, len(ns))
	for i, n := range ns {
		result[i] = openapi.ShellNotice(n)
	}
	return result
}
func navigationDTO(n shell.Navigation) openapi.Navigation {
	out := openapi.Navigation{Hidden: n.Hidden, ShowFeaturedBalances: n.ShowFeaturedBalances}
	for _, item := range n.Order {
		out.Order = append(out.Order, openapi.NavigationItem{Kind: openapi.NavigationItemKind(item.Kind), PageId: item.PageID, Label: item.Label})
	}
	return out
}
func (s *strictServer) GetShell(ctx context.Context, _ openapi.GetShellRequestObject) (openapi.GetShellResponseObject, error) {
	st, err := s.deps.Shell.Get(ctx)
	if err != nil {
		return nil, err
	}
	n, d := st.Navigation, st.DefaultPage
	r := openapi.GetShell200JSONResponse{
		Navigation:  openapi.NavigationSetting{Effective: navigationDTO(n.Effective), Revision: n.Revision, Notices: shellNotices(n.Notices)},
		DefaultPage: openapi.DefaultPageSetting{Effective: openapi.DefaultPage(d.Effective), Value: (*openapi.DefaultPage)(d.Value), Revision: d.Revision, Notices: shellNotices(d.Notices)},
	}
	if n.Value != nil {
		r.Navigation.Value = new(navigationDTO(*n.Value))
	}
	roles := st.Roles
	r.PageRoles = openapi.PageRolesSetting{Effective: openapi.PageRolesEffective{}, Revision: roles.Revision, Notices: shellNotices(roles.Notices)}
	if roles.Value != nil {
		r.PageRoles.Value = &roles.Value
	}
	for name, target := range roles.Effective {
		read := openapi.PageRoleTarget{PageId: target.PageID}
		if target.Default {
			read.View = new(openapi.PageViewModeDefault)
		}
		r.PageRoles.Effective[name] = read
	}
	for _, p := range st.Pages {
		r.Pages = append(r.Pages, openapi.PageSummary{Id: p.ID, Title: p.Title, Source: openapi.PageSource(p.Source)})
	}
	return r, nil
}
func (s *strictServer) ReplaceNavigation(ctx context.Context, r openapi.ReplaceNavigationRequestObject) (openapi.ReplaceNavigationResponseObject, error) {
	v := r.Body.Value
	input := shell.Navigation{Order: make([]shell.Item, 0, len(v.Order)), Hidden: v.Hidden, ShowFeaturedBalances: v.ShowFeaturedBalances}
	for _, item := range v.Order {
		input.Order = append(input.Order, shell.Item{Kind: string(item.Kind), PageID: item.PageId, Label: item.Label})
	}
	rev, err := s.deps.Shell.SetNavigation(ctx, r.Body.ExpectedRevision, &input)
	if err != nil {
		return nil, err
	}
	return openapi.ReplaceNavigation200JSONResponse{Revision: rev}, nil
}
func (s *strictServer) DeleteNavigation(ctx context.Context, r openapi.DeleteNavigationRequestObject) (openapi.DeleteNavigationResponseObject, error) {

	rev, err := s.deps.Shell.SetNavigation(ctx, r.Params.ExpectedRevision, nil)
	if err != nil {
		return nil, err
	}
	return openapi.DeleteNavigation200JSONResponse{Revision: rev}, nil
}
func (s *strictServer) ReplaceDefaultPage(ctx context.Context, r openapi.ReplaceDefaultPageRequestObject) (openapi.ReplaceDefaultPageResponseObject, error) {
	input := shell.DefaultPage(r.Body.Value)
	rev, err := s.deps.Shell.SetDefaultPage(ctx, r.Body.ExpectedRevision, &input)
	if err != nil {
		return nil, err
	}
	return openapi.ReplaceDefaultPage200JSONResponse{Revision: rev}, nil
}
func (s *strictServer) DeleteDefaultPage(ctx context.Context, r openapi.DeleteDefaultPageRequestObject) (openapi.DeleteDefaultPageResponseObject, error) {

	rev, err := s.deps.Shell.SetDefaultPage(ctx, r.Params.ExpectedRevision, nil)
	if err != nil {
		return nil, err
	}
	return openapi.DeleteDefaultPage200JSONResponse{Revision: rev}, nil
}
func (s *strictServer) ReplacePageRoles(ctx context.Context, r openapi.ReplacePageRolesRequestObject) (openapi.ReplacePageRolesResponseObject, error) {
	rev, err := s.deps.Shell.SetPageRoles(ctx, r.Body.ExpectedRevision, r.Body.Value)
	if err != nil {
		return nil, err
	}
	return openapi.ReplacePageRoles200JSONResponse{Revision: rev}, nil
}
func (s *strictServer) DeletePageRoles(ctx context.Context, r openapi.DeletePageRolesRequestObject) (openapi.DeletePageRolesResponseObject, error) {
	rev, err := s.deps.Shell.SetPageRoles(ctx, r.Params.ExpectedRevision, nil)
	if err != nil {
		return nil, err
	}
	return openapi.DeletePageRoles200JSONResponse{Revision: rev}, nil
}
