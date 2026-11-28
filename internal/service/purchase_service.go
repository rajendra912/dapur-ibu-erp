package service

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/rajendra912/dapur-ibu-erp/internal/models"
	"github.com/rajendra912/dapur-ibu-erp/internal/repository"

	"github.com/shopspring/decimal"
)

type PurchaseService struct{ repo *repository.PurchaseRepo }

func NewPurchaseService(repo *repository.PurchaseRepo) *PurchaseService {
	return &PurchaseService{repo: repo}
}

// Create menyimpan nota beli lalu memanggil RecordMovement (mutasi IN milik modul gudang)
// untuk setiap barang. Stok, moving_avg_cost, material_price_logs, dan stock_movements
// semuanya diurus RecordMovement, jadi tidak ada logika stok ganda di sini.
func (s *PurchaseService) Create(ctx context.Context, req models.PurchaseRequest) (*models.Purchase, error) {
	req.InvoiceNo = strings.TrimSpace(req.InvoiceNo)
	if req.InvoiceNo == "" {
		return nil, validationErr("invoice_no wajib diisi")
	}
	if req.PurchaseDate == "" {
		req.PurchaseDate = time.Now().Format("2006-01-02")
	} else if _, err := time.Parse("2006-01-02", req.PurchaseDate); err != nil {
		return nil, validationErr("purchase_date harus berformat YYYY-MM-DD")
	}
	if len(req.Items) == 0 {
		return nil, validationErr("items tidak boleh kosong")
	}
	var total float64
	for i, l := range req.Items {
		if l.ItemID <= 0 || l.QtyPurchaseUnit <= 0 || l.UnitPrice < 0 {
			return nil, validationErr("items[%d]: item_id, qty_purchase_unit (>0), dan unit_price (>=0) harus valid", i)
		}
		total += l.QtyPurchaseUnit * l.UnitPrice
	}

	result := &models.Purchase{
		InvoiceNo: req.InvoiceNo, Supplier: req.Supplier, PurchaseDate: req.PurchaseDate, TotalAmount: total,
	}

	// Satu transaksi: nota + semua mutasi IN. Gagal di satu baris = seluruh nota dibatalkan.
	err := s.repo.WithTx(ctx, func(tx *sql.Tx) error {
		purchaseID, err := s.repo.InsertPurchase(ctx, tx, req.InvoiceNo, req.Supplier, req.PurchaseDate, total)
		if err != nil {
			return err
		}
		result.ID = purchaseID
		pid := int64(purchaseID)

		for _, l := range req.Items {
			before, err := s.repo.GetItemForUpdate(ctx, tx, l.ItemID) // validasi item + ambil conversion_ratio
			if err != nil {
				return err
			}
			if before.ConversionRatio <= 0 {
				return validationErr("item id %d memiliki conversion_ratio <= 0", l.ItemID)
			}
			ratio := decimal.NewFromFloat(before.ConversionRatio)
			qtyUsage := decimal.NewFromFloat(l.QtyPurchaseUnit).Mul(ratio)       // satuan beli -> satuan pakai
			costPerUsage := decimal.NewFromFloat(l.UnitPrice).Div(ratio)         // harga per satuan pakai

			_, err = RecordMovement(tx, models.Movement{
				ItemID: int64(l.ItemID), MoveType: "IN",
				QtyChange: qtyUsage, UnitCost: costPerUsage, PurchaseID: &pid,
			})
			if errors.Is(err, ErrQtyInvalid) {
				return validationErr("items: jumlah beli terlalu kecil setelah dikonversi")
			}
			if err != nil {
				return err
			}

			after, err := s.repo.GetItemForUpdate(ctx, tx, l.ItemID) // baca hasil akhir untuk respons
			if err != nil {
				return err
			}
			result.Lines = append(result.Lines, models.PurchaseLineResult{
				ItemID: l.ItemID, QtyUsageUnit: qtyUsage.InexactFloat64(), CostPerUsage: costPerUsage.InexactFloat64(),
				OldAvgCost: before.MovingAvgCost, NewAvgCost: after.MovingAvgCost, StockAfter: after.StockQty,
			})
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (s *PurchaseService) List(ctx context.Context) ([]models.Purchase, error) {
	return s.repo.List(ctx)
}