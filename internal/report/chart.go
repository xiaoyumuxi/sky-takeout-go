package report

import (
	"context"
	"fmt"
	"math"
)

// === Chart APIs ===

func (s *Service) AmountCollect(ctx context.Context, date string) (*AmountCollect, error) {
	payTotal, err := s.store.PaidAmountByDate(ctx, date)
	if err != nil {
		return nil, err
	}
	noPayTotal, err := s.store.UnpaidAmountByDate(ctx, date)
	if err != nil {
		return nil, err
	}
	personCount, err := s.store.PersonCountByDate(ctx, date)
	if err != nil {
		return nil, err
	}
	return &AmountCollect{
		PayTotal:    round2(payTotal),
		NoPayTotal:  round2(noPayTotal),
		TotalPerson: personCount,
	}, nil
}

func (s *Service) DayCollect(ctx context.Context, begin, end string) (*AmountCollect, error) {
	dates := buildDateList(begin, end)
	var payTotal, noPayTotal float64
	var totalPerson int64
	for _, d := range dates {
		pt, _ := s.store.PaidAmountByDate(ctx, d)
		npt, _ := s.store.UnpaidAmountByDate(ctx, d)
		pc, _ := s.store.PersonCountByDate(ctx, d)
		payTotal += pt
		noPayTotal += npt
		totalPerson += pc
	}
	return &AmountCollect{
		PayTotal:    round2(payTotal),
		NoPayTotal:  round2(noPayTotal),
		TotalPerson: totalPerson,
	}, nil
}

func (s *Service) HourCollect(ctx context.Context, dataType int, date string) (*HourCollect, error) {
	hours := make([]string, 0, 24)
	for h := 0; h < 24; h++ {
		hours = append(hours, fmt.Sprintf("%02d:00", h))
	}

	series := make([]float64, 24)
	if dataType == 1 {
		results, err := s.store.HourlyAmountByDate(ctx, date)
		if err != nil {
			return nil, err
		}
		for _, r := range results {
			if r.Hour >= 0 && r.Hour < 24 {
				series[r.Hour] = round2(r.Amount)
			}
		}
	} else {
		results, err := s.store.HourlyCountByDate(ctx, date)
		if err != nil {
			return nil, err
		}
		for _, r := range results {
			if r.Hour >= 0 && r.Hour < 24 {
				series[r.Hour] = float64(r.Count)
			}
		}
	}
	return &HourCollect{Xaxis: hours, Series: series}, nil
}

func (s *Service) DayAmountCollect(ctx context.Context, dataType int, begin, end string) (*HourCollect, error) {
	dates := buildDateList(begin, end)
	if dates == nil {
		return &HourCollect{Xaxis: []string{}, Series: []float64{}}, nil
	}

	xaxis := make([]string, len(dates))
	series := make([]float64, len(dates))
	for i, d := range dates {
		xaxis[i] = d
		if dataType == 1 {
			if pt, err := s.store.PaidAmountByDate(ctx, d); err == nil {
				series[i] = round2(pt)
			}
		} else {
			if results, err := s.store.HourlyCountByDate(ctx, d); err == nil {
				var total int64
				for _, r := range results {
					total += r.Count
				}
				series[i] = float64(total)
			}
		}
	}
	return &HourCollect{Xaxis: xaxis, Series: series}, nil
}

func (s *Service) PayTypeCollect(ctx context.Context, date string) ([]PayTypeItem, error) {
	results, err := s.store.PayMethodStatsByDate(ctx, date)
	if err != nil {
		return nil, err
	}
	return payTypeItems(results), nil
}

func (s *Service) DatePayTypeCollect(ctx context.Context, begin, end string) ([]PayTypeItem, error) {
	results, err := s.store.PayMethodStatsByDateRange(ctx, begin, end)
	if err != nil {
		return nil, err
	}
	return payTypeItems(results), nil
}

func payTypeItems(results []PayMethodAmount) []PayTypeItem {
	var total float64
	for _, r := range results {
		total += r.Amount
	}
	items := make([]PayTypeItem, 0, len(results))
	for _, r := range results {
		name := "微信"
		if r.PayMethod == 2 {
			name = "支付宝"
		}
		percent := 0.0
		if total > 0 {
			percent = math.Round(r.Amount/total*10000) / 100
		}
		items = append(items, PayTypeItem{Name: name, Percent: percent, Value: round2(r.Amount)})
	}
	return items
}

func (s *Service) PrivilegeCollect(ctx context.Context, date string) (*Privilege, error) {
	// 目前没有优惠相关数据表，返回空。
	return &Privilege{DataList: []PayTypeItem{}}, nil
}

func (s *Service) PrivilegeByDate(ctx context.Context, begin, end string) (*Privilege, error) {
	return &Privilege{DataList: []PayTypeItem{}}, nil
}

func (s *Service) CategoryCollect(ctx context.Context, dataType int, date string) ([]PayTypeItem, error) {
	results, err := s.store.CategorySalesByDate(ctx, date)
	if err != nil {
		return nil, err
	}
	return categoryItems(results, dataType), nil
}

func (s *Service) DateCategoryCollect(ctx context.Context, dataType int, begin, end string) ([]PayTypeItem, error) {
	results, err := s.store.CategorySalesByDateRange(ctx, begin, end)
	if err != nil {
		return nil, err
	}
	return categoryItems(results, dataType), nil
}

func categoryItems(results []CategorySales, dataType int) []PayTypeItem {
	var total float64
	for _, r := range results {
		if dataType == 1 {
			total += r.Value
		} else {
			total += float64(r.Count)
		}
	}
	items := make([]PayTypeItem, 0, len(results))
	for _, r := range results {
		val := r.Value
		if dataType != 1 {
			val = float64(r.Count)
		}
		percent := 0.0
		if total > 0 {
			percent = math.Round(val/total*10000) / 100
		}
		items = append(items, PayTypeItem{Name: r.Name, Percent: percent, Value: round2(val)})
	}
	return items
}

func (s *Service) CurrentDishRank(ctx context.Context, date string) (*HourCollect, error) {
	results, err := s.store.DishRankingByDate(ctx, date)
	if err != nil {
		return nil, err
	}
	return dishRank(results), nil
}

func (s *Service) DishRankForDate(ctx context.Context, begin, end string) (*HourCollect, error) {
	results, err := s.store.DishRankingByDateRange(ctx, begin, end)
	if err != nil {
		return nil, err
	}
	return dishRank(results), nil
}

func dishRank(results []DishSalesRanking) *HourCollect {
	xaxis := make([]string, len(results))
	series := make([]float64, len(results))
	for i, r := range results {
		xaxis[i] = r.Name
		series[i] = round2(r.Total)
	}
	return &HourCollect{Xaxis: xaxis, Series: series}
}
