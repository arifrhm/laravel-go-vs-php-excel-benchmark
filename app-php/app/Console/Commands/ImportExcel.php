<?php

namespace App\Console\Commands;

use Illuminate\Console\Command;
use Illuminate\Support\Facades\DB;
use OpenSpout\Reader\XLSX\Reader;

class ImportExcel extends Command
{
    protected $signature = 'import:excel';
    protected $description = 'Import 1M Excel rows into MySQL using OpenSpout streaming';

    public function handle(): int
    {
        $start = microtime(true);

        DB::disableQueryLog();
        DB::table('employees')->truncate();

        $reader = new Reader();
        $reader->open(base_path('../data_1m.xlsx'));

        $batch = [];
        $batchSize = 1000;
        $total = 0;
        $rowIdx = 0;

        foreach ($reader->getSheetIterator() as $sheet) {
            foreach ($sheet->getRowIterator() as $row) {
                $rowIdx++;
                if ($rowIdx === 1) {
                    continue; // skip header
                }
                $cells = $row->toArray();
                if (count($cells) < 9) {
                    continue;
                }
                $batch[] = [
                    'name' => (string) $cells[0],
                    'email' => (string) $cells[1],
                    'department' => (string) $cells[2],
                    'salary' => (int) $cells[3],
                    'status' => (string) $cells[4],
                    'phone' => (string) $cells[5],
                    'city' => (string) $cells[6],
                    'country' => (string) $cells[7],
                    'notes' => (string) $cells[8],
                ];
                $total++;

                if ($total % $batchSize === 0) {
                    DB::table('employees')->insert($batch);
                    $batch = [];
                }
            }
            break; // Sheet1 only
        }

        if (! empty($batch)) {
            DB::table('employees')->insert($batch);
        }

        $reader->close();

        $elapsed = microtime(true) - $start;
        $this->line(sprintf('Imported %d rows in %.3fs', $total, $elapsed));

        return self::SUCCESS;
    }
}
